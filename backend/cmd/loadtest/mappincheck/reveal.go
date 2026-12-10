package main

import (
	"compress/gzip"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type sessionTimes struct {
	lockAt, finishAt *time.Time
}

type observation struct {
	metric string // obs_geometry, obs_points or reveal_missing
	at     time.Time
	tags   map[string]string
}

type revealResult struct {
	geometry, points int // observations
	leakGeometry     int // geometry before the session finished
	leakPoints       int // points before the session locked
	leakNoSession    int // answers on a page without a session
	unknownSession   int
	missing          []missingReveal
	leaks            []string
}

type missingReveal struct {
	lag     time.Duration // after the transition that should have revealed it
	field   string
	session string
}

// parseSessionTime parses a Postgres timestamptz export ("2026-12-10 11:22:14.030616+00").
func parseSessionTime(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02 15:04:05.999999-07", s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func readSessions(path string) (map[string]sessionTimes, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("sessions.csv is empty")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[h] = i
	}
	sessions := make(map[string]sessionTimes, len(rows)-1)
	for _, r := range rows[1:] {
		lock, err := parseSessionTime(r[col["lock_at"]])
		if err != nil {
			return nil, fmt.Errorf("lock_at: %w", err)
		}
		finish, err := parseSessionTime(r[col["finish_at"]])
		if err != nil {
			return nil, fmt.Errorf("finish_at: %w", err)
		}
		sessions[strings.TrimSpace(r[col["id"]])] = sessionTimes{lockAt: lock, finishAt: finish}
	}
	return sessions, nil
}

func parseTags(s string) map[string]string {
	tags := map[string]string{}
	for kv := range strings.SplitSeq(s, "&") {
		if k, v, ok := strings.Cut(kv, "="); ok {
			tags[k] = v
		}
	}
	return tags
}

// readObservations streams one k6 CSV (gzip) and returns the reveal samples.
func readObservations(r io.Reader) ([]observation, error) {
	cr := csv.NewReader(r)
	cr.ReuseRecord = true
	header, err := cr.Read()
	if err != nil {
		return nil, err
	}
	idx := map[string]int{}
	for i, h := range header {
		idx[h] = i
	}
	iName, iTS, iTags := idx["metric_name"], idx["timestamp"], idx["extra_tags"]
	var obs []observation
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return obs, nil
		}
		if err != nil {
			return nil, err
		}
		switch row[iName] {
		case "obs_geometry", "obs_points", "reveal_missing":
		default:
			continue
		}
		sec, err := strconv.ParseFloat(row[iTS], 64)
		if err != nil {
			return nil, fmt.Errorf("timestamp %q: %w", row[iTS], err)
		}
		obs = append(obs, observation{
			metric: row[iName],
			at:     time.Unix(0, int64(sec*float64(time.Second))),
			tags:   parseTags(row[iTags]),
		})
	}
}

// classify applies the rules: a sample is taken after the server decided
// what to show, and k6 timestamps are whole seconds, so an observation at t is
// a leak only if t + 1s is not after the transition.
func classify(sessions map[string]sessionTimes, obs []observation) revealResult {
	var res revealResult
	for _, o := range obs {
		sid := o.tags["session"]
		s, known := sessions[sid]
		if o.metric == "reveal_missing" {
			bound := s.lockAt
			if o.tags["field"] == "geometry" {
				bound = s.finishAt
			}
			if known && bound != nil {
				res.missing = append(res.missing, missingReveal{lag: o.at.Sub(*bound), field: o.tags["field"], session: sid})
			}
			continue
		}
		if o.metric == "obs_geometry" {
			res.geometry++
		} else {
			res.points++
		}
		switch {
		case sid == "none":
			res.leakNoSession++
			continue
		case !known:
			res.unknownSession++
			continue
		}
		bound := s.lockAt
		if o.metric == "obs_geometry" {
			bound = s.finishAt
		}
		if bound == nil || !o.at.Add(time.Second).After(*bound) {
			if o.metric == "obs_geometry" {
				res.leakGeometry++
			} else {
				res.leakPoints++
			}
			if len(res.leaks) < 10 {
				res.leaks = append(res.leaks, fmt.Sprintf("%s session=%s at=%s reported=%s", o.metric, sid, o.at.UTC().Format(time.RFC3339), o.tags["reported"]))
			}
		}
	}
	return res
}

func runReveal(runDir string, out io.Writer) (bool, error) {
	sessions, err := readSessions(filepath.Join(runDir, "server", "sessions.csv"))
	if err != nil {
		return false, err
	}
	paths, err := filepath.Glob(filepath.Join(runDir, "generator*", "shard*.csv.gz"))
	if err != nil {
		return false, err
	}
	var obs []observation
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return false, err
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return false, fmt.Errorf("%s: %w", p, err)
		}
		o, err := readObservations(gz)
		f.Close()
		if err != nil {
			return false, fmt.Errorf("%s: %w", p, err)
		}
		obs = append(obs, o...)
	}
	res := classify(sessions, obs)
	for _, l := range res.leaks {
		fmt.Fprintln(out, "  LEAK", l)
	}
	fmt.Fprintf(out, "observations geometry=%d points=%d sessions=%d\n", res.geometry, res.points, len(sessions))
	fmt.Fprintf(out, "leaks geometry=%d points=%d no_session=%d unknown_session=%d\n",
		res.leakGeometry, res.leakPoints, res.leakNoSession, res.unknownSession)
	if len(res.missing) > 0 {
		// Hidden although the page reports the state that reveals it: within
		// ~1s of the transition one request straddled the commit
		sort.Slice(res.missing, func(i, j int) bool { return res.missing[i].lag > res.missing[j].lag })
		late := 0
		for _, m := range res.missing {
			if m.lag > 2*time.Second {
				late++
			}
		}
		fmt.Fprintf(out, "reveal_missing=%d more_than_2s_after_transition=%d max_lag=%s\n",
			len(res.missing), late, res.missing[0].lag.Round(time.Second))
		for _, m := range res.missing[:min(late, 10)] {
			fmt.Fprintf(out, "  late missing %s session=%s %s after the transition\n", m.field, m.session, m.lag.Round(time.Second))
		}
	}
	return res.leakGeometry+res.leakPoints+res.leakNoSession+res.unknownSession == 0, nil
}
