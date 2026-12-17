package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWait(t *testing.T) {
	soon := func(d time.Duration) time.Time { return time.Now().Add(d) }

	t.Run("answers at once when pings were missed", func(t *testing.T) {
		h := newHub()
		require.NoError(t, h.read(strings.NewReader("a\nb\n")))
		assert.Equal(t, 2, h.wait(0, soon(time.Minute), time.Time{}, 0))
	})

	t.Run("a ping wakes every waiting client", func(t *testing.T) {
		h := newHub()
		got := make(chan int, 3)
		for range 3 {
			go func() { got <- h.wait(0, soon(time.Minute), time.Time{}, 0) }()
		}
		time.Sleep(20 * time.Millisecond)
		assert.Empty(t, got)
		h.ping()
		for range 3 {
			assert.Equal(t, 1, <-got)
		}
	})

	t.Run("without a ping it answers after at until", func(t *testing.T) {
		h := newHub()
		h.ping()
		start := time.Now()
		assert.Equal(t, 1, h.wait(1, soon(30*time.Millisecond), time.Time{}, 0))
		assert.GreaterOrEqual(t, time.Since(start), 30*time.Millisecond)
	})

	t.Run("held back until not_before, covering pings that arrive meanwhile", func(t *testing.T) {
		h := newHub()
		h.ping()
		start := time.Now()
		go func() {
			time.Sleep(10 * time.Millisecond)
			h.ping()
		}()
		assert.Equal(t, 2, h.wait(0, soon(time.Minute), soon(50*time.Millisecond), 0))
		assert.GreaterOrEqual(t, time.Since(start), 50*time.Millisecond)
	})

	t.Run("a number it can't read is refused, not taken as 0", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newHub().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/wait?after=0&until=1797426000123.5", nil))
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("still due when not_before is after until", func(t *testing.T) {
		h := newHub()
		h.ping()
		assert.Equal(t, 0, h.wait(0, soon(20*time.Millisecond), soon(time.Minute), 0))
	})
}
