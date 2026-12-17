// Command pinghub stands in for the app's Firestore listener in a load test.
// It runs next to k6 on a generator and turns every line on stdin (a session
// change on the server, see loadtest-lt.sh sched-run) into a ping for all the
// clients waiting on
//
//	GET /wait?after=N&until=MS[&jitter=MS][&not_before=MS]
//
// which answers with the number of pings so far once it is above N, then held
// back by a random 0..jitter and until not_before. If that takes until `until`
// it answers N: the ping is still due and the next call picks it up.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type hub struct {
	mu    sync.Mutex
	count int
	next  chan struct{} // closed on the next ping
}

func newHub() *hub { return &hub{next: make(chan struct{})} }

func (h *hub) ping() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.count++
	close(h.next)
	h.next = make(chan struct{})
}

func (h *hub) state() (int, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.count, h.next
}

func (h *hub) wait(after int, until, notBefore time.Time, jitter time.Duration) int {
	deadline := time.NewTimer(time.Until(until))
	defer deadline.Stop()
	for {
		count, next := h.state()
		if count > after {
			break
		}
		select {
		case <-next:
		case <-deadline.C:
			return after
		}
	}

	at := time.Now()
	if jitter > 0 {
		at = at.Add(rand.N(jitter))
	}
	if at.Before(notBefore) {
		at = notBefore
	}
	select {
	case <-time.After(time.Until(at)):
		count, _ := h.state()
		return count
	case <-deadline.C:
		return after
	}
}

func (h *hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var bad error
	ms := func(name string) int64 {
		raw := r.URL.Query().Get(name)
		if raw == "" {
			return 0
		}
		v, err := strconv.ParseInt(raw, 10, 64)
		bad = errors.Join(bad, err)
		return v
	}
	after, until, notBefore, jitter := ms("after"), ms("until"), ms("not_before"), ms("jitter")
	if bad != nil {
		http.Error(w, bad.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprint(w, h.wait(int(after), time.UnixMilli(until), time.UnixMilli(notBefore), time.Duration(jitter)*time.Millisecond))
}

func (h *hub) read(r io.Reader) error {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		h.ping()
	}
	return sc.Err()
}

func main() {
	h := newHub()
	go func() {
		if err := h.read(os.Stdin); err != nil {
			log.Printf("stdin: %v", err)
		}
	}()
	http.Handle("/wait", h)
	log.Fatal(http.ListenAndServe("127.0.0.1:9777", nil))
}
