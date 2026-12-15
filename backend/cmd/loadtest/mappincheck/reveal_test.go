package main

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseSessionTime(t *testing.T) {
	got, err := parseSessionTime("2026-12-10 11:22:14.030616+00")
	require.NoError(t, err)
	assert.Equal(t, at("2026-12-10T11:22:14.030616Z"), got.UTC())

	got, err = parseSessionTime("2026-12-10 11:22:14+00")
	require.NoError(t, err)
	assert.Equal(t, at("2026-12-10T11:22:14Z"), got.UTC())

	got, err = parseSessionTime("")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestClassify(t *testing.T) {
	sessions := map[string]sessionTimes{
		"S1": {lockAt: new(at("2026-12-10T12:00:00Z")), finishAt: new(at("2026-12-10T12:00:30Z"))},
		"S2": {}, // still OPEN
	}
	obs := func(metric, ts, session string) observation {
		return observation{metric: metric, at: at(ts), tags: map[string]string{"session": session, "field": "points"}}
	}

	t.Run("geometry before FINISH is a leak", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_geometry", "2026-12-10T12:00:20Z", "S1")})
		assert.Equal(t, 1, res.leakGeometry)
	})
	t.Run("geometry in the second before FINISH may be after it", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_geometry", "2026-12-10T12:00:29.5Z", "S1")})
		assert.Equal(t, 0, res.leakGeometry)
	})
	t.Run("points after LOCK are fine", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_points", "2026-12-10T12:00:05Z", "S1")})
		assert.Equal(t, 0, res.leakPoints)
		assert.Equal(t, 1, res.points)
	})
	t.Run("points before LOCK are a leak", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_points", "2026-12-10T11:59:00Z", "S1")})
		assert.Equal(t, 1, res.leakPoints)
	})
	t.Run("anything from a session that never locked is a leak", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_points", "2026-12-10T13:00:00Z", "S2")})
		assert.Equal(t, 1, res.leakPoints)
	})
	t.Run("answers on a page without a session are a leak", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_geometry", "2026-12-10T13:00:00Z", "none")})
		assert.Equal(t, 1, res.leakNoSession)
	})
	t.Run("an unknown session is counted", func(t *testing.T) {
		res := classify(sessions, []observation{obs("obs_geometry", "2026-12-10T13:00:00Z", "S9")})
		assert.Equal(t, 1, res.unknownSession)
	})
	t.Run("missing reveals are measured from their transition", func(t *testing.T) {
		res := classify(sessions, []observation{obs("reveal_missing", "2026-12-10T12:00:12Z", "S1")})
		require.Len(t, res.missing, 1)
		assert.Equal(t, 12*time.Second, res.missing[0].lag)
	})
}

func writeGzip(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, gz.Close())
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))
}

func TestRunReveal(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "server"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "server", "sessions.csv"), []byte(
		"id,quiz_id,state,created_at,open_at,lock_at,finish_at\n"+
			"S1,Q,FINISHED,2026-12-10 11:00:00+00,,2026-12-10 12:00:00.5+00,2026-12-10 12:00:30.25+00\n"), 0o644))
	header := "metric_name,timestamp,metric_value,check,error,error_code,expected_response,group,method,name,proto,scenario,service,status,subproto,tls_version,url,extra_tags,metadata\n"
	clean := strings.Join([]string{
		"obs_points," + "1796904005" + ",1,,,,,,,,,players,,,,,,kind=play&session=S1&reported=LOCKED,",
		"obs_geometry," + "1796904040" + ",1,,,,,,,,,players,,,,,,session=S1&reported=FINISHED,",
		"http_reqs,1796904040,1,,,,,,,,,players,,,,,,,",
	}, "\n") + "\n"
	// 2026-12-10T12:00:05Z = 1796904005, after S1's lock; 12:00:40 after its finish
	writeGzip(t, filepath.Join(dir, "generator0", "shard0.csv.gz"), header+clean)

	var out bytes.Buffer
	ok, err := runReveal(dir, &out)
	require.NoError(t, err)
	assert.True(t, ok, out.String())
	assert.Contains(t, out.String(), "observations geometry=1 points=1 sessions=1")

	// Geometry 10s before the finish
	writeGzip(t, filepath.Join(dir, "generator1", "shard1.csv.gz"),
		header+"obs_geometry,1796904020,1,,,,,,,,,players,,,,,,session=S1&reported=OPEN,\n")
	out.Reset()
	ok, err = runReveal(dir, &out)
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Contains(t, out.String(), "leaks geometry=1 points=0")
}
