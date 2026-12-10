package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
)

type point struct{ X, Y int64 }

type pinRow struct {
	ResponseID string
	QuestionID string
	Pin        point
	Stored     *int64
	Mode       string
	Points     int64
	W, H       int64
	Target     point
	Full, Zero int64
	Polygon    []point
}

// roundHalfAway rounds .5 away from zero, as Go's math.Round does. Not
// math.Round itself, so the oracle doesn't share the implementation it checks.
func roundHalfAway(x float64) int64 {
	if x < 0 {
		return -int64(math.Floor(-x + 0.5))
	}
	return int64(math.Floor(x + 0.5))
}

func onSegment(p, a, b point) bool {
	if (b.X-a.X)*(p.Y-a.Y)-(b.Y-a.Y)*(p.X-a.X) != 0 {
		return false
	}
	return min(a.X, b.X) <= p.X && p.X <= max(a.X, b.X) && min(a.Y, b.Y) <= p.Y && p.Y <= max(a.Y, b.Y)
}

// inside reports a pin inside or on the polygon's boundary, by winding number
// (the server uses a crossing rule).
func inside(p point, poly []point) bool {
	n := len(poly)
	for i := range poly {
		if onSegment(p, poly[i], poly[(i+1)%n]) {
			return true
		}
	}
	wn := 0
	for i := range poly {
		a, b := poly[i], poly[(i+1)%n]
		cross := (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
		if a.Y <= p.Y {
			if b.Y > p.Y && cross > 0 {
				wn++
			}
		} else if b.Y <= p.Y && cross < 0 {
			wn--
		}
	}
	return wn != 0
}

func expectedPoints(r pinRow) int64 {
	if r.Mode == "POLYGON" {
		if inside(r.Pin, r.Polygon) {
			return r.Points
		}
		return 0
	}
	d := math.Hypot(float64(r.Pin.X-r.Target.X), float64(r.Pin.Y-r.Target.Y))
	switch {
	case d <= float64(r.Full):
		return r.Points
	case d >= float64(r.Zero):
		return 0
	default:
		return roundHalfAway(float64(r.Points) * (float64(r.Zero) - d) / float64(r.Zero-r.Full))
	}
}

// isHalfCase reports a POINT_RADIUS pin whose exact score ends in .5, where
// rounding half to even would differ.
func isHalfCase(r pinRow) bool {
	if r.Mode == "POLYGON" {
		return false
	}
	d := math.Hypot(float64(r.Pin.X-r.Target.X), float64(r.Pin.Y-r.Target.Y))
	if d <= float64(r.Full) || d >= float64(r.Zero) {
		return false
	}
	raw := float64(r.Points) * (float64(r.Zero) - d) / float64(r.Zero-r.Full)
	return math.Abs(raw-math.Floor(raw)-0.5) < 1e-12
}

var polygonVertex = regexp.MustCompile(`\(([-\d.e]+),([-\d.e]+)\)`)

// wholePixel parses a Postgres float8 coordinate that must be a whole number.
func wholePixel(s string) (int64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	if f != math.Trunc(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("%s is not a whole pixel", s)
	}
	return int64(f), nil
}

func parsePinRow(rec map[string]string) (pinRow, error) {
	r := pinRow{ResponseID: rec["response_id"], QuestionID: rec["question_id"], Mode: rec["map_scoring_mode"]}
	var err error
	ints := []struct {
		dst *int64
		col string
	}{{&r.Pin.X, "x"}, {&r.Pin.Y, "y"}, {&r.Points, "points"}, {&r.W, "map_width"}, {&r.H, "map_height"}}
	if r.Mode == "POINT_RADIUS" {
		ints = append(ints, []struct {
			dst *int64
			col string
		}{{&r.Target.X, "tx"}, {&r.Target.Y, "ty"}, {&r.Full, "map_full_points_radius"}, {&r.Zero, "map_zero_points_radius"}}...)
	}
	for _, f := range ints {
		if *f.dst, err = wholePixel(rec[f.col]); err != nil {
			return r, fmt.Errorf("%s: %w", f.col, err)
		}
	}
	if r.Mode == "POLYGON" {
		for _, m := range polygonVertex.FindAllStringSubmatch(rec["polygon"], -1) {
			x, errX := wholePixel(m[1])
			y, errY := wholePixel(m[2])
			if err := errors.Join(errX, errY); err != nil {
				return r, fmt.Errorf("polygon: %w", err)
			}
			r.Polygon = append(r.Polygon, point{x, y})
		}
	}
	if s := rec["points_earned"]; s != "" {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return r, fmt.Errorf("points_earned: %w", err)
		}
		r.Stored = &v
	}
	return r, nil
}

type questionStats struct{ n, mismatch, full, zero int }

func runOracle(path string, out io.Writer) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	return checkPins(f, out)
}

func checkPins(in io.Reader, out io.Writer) (bool, error) {
	cr := csv.NewReader(in)
	header, err := cr.Read()
	if err != nil {
		return false, fmt.Errorf("read header: %w", err)
	}
	var total, mismatch, invalid, half, shown int
	byQuestion := map[string]*questionStats{}
	for {
		row, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return false, err
		}
		rec := make(map[string]string, len(header))
		for i, h := range header {
			rec[h] = row[i]
		}
		total++
		q := byQuestion[rec["question_id"]]
		if q == nil {
			q = &questionStats{}
			byQuestion[rec["question_id"]] = q
		}
		q.n++
		r, err := parsePinRow(rec)
		if err == nil && (r.Pin.X < 0 || r.Pin.X > r.W || r.Pin.Y < 0 || r.Pin.Y > r.H) {
			err = errors.New("outside the map")
		}
		if err != nil {
			invalid++
			if shown < 10 {
				fmt.Fprintf(out, "  invalid pin %s: %v\n", rec["response_id"], err)
				shown++
			}
			continue
		}
		want := expectedPoints(r)
		if isHalfCase(r) {
			half++
		}
		if r.Stored == nil || *r.Stored != want {
			mismatch++
			q.mismatch++
			if shown < 10 {
				got := "NULL"
				if r.Stored != nil {
					got = strconv.FormatInt(*r.Stored, 10)
				}
				fmt.Fprintf(out, "  MISMATCH %s q=%s pin=(%d,%d) stored=%s expected=%d\n", r.ResponseID, r.QuestionID, r.Pin.X, r.Pin.Y, got, want)
				shown++
			}
		}
		if want == r.Points {
			q.full++
		}
		if want == 0 {
			q.zero++
		}
	}
	fmt.Fprintf(out, "pins=%d oracle_mismatch=%d invalid_stored=%d exact_half_cases=%d\n", total, mismatch, invalid, half)
	ids := make([]string, 0, len(byQuestion))
	for id := range byQuestion {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		q := byQuestion[id]
		fmt.Fprintf(out, "  %s: n=%d mismatch=%d full_points=%d zero_points=%d\n", id, q.n, q.mismatch, q.full, q.zero)
	}
	return mismatch == 0 && invalid == 0, nil
}
