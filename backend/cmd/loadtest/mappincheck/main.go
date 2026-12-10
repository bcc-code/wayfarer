// Command mappincheck verifies a MAP_PIN load-test run (scripts/loadtest-mappin.sh).
//
//	go run ./cmd/loadtest/mappincheck oracle <run-dir>/server/pins.csv
//	go run ./cmd/loadtest/mappincheck reveal <run-dir>
//
// oracle re-scores every stored pin with the rules in
// notes/quiz-map-pin-question.md, written independently of
// internal/services/quizgrading. reveal compares the pages k6 saw carrying
// answers (obs_geometry/obs_points, k6/mappin-multisession.js) with each
// session's lock_at/finish_at. Both exit 1 on a mismatch or leak.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: mappincheck oracle <pins.csv> | mappincheck reveal <run-dir>")
		os.Exit(2)
	}
	var (
		ok  bool
		err error
	)
	switch os.Args[1] {
	case "oracle":
		ok, err = runOracle(os.Args[2], os.Stdout)
	case "reveal":
		ok, err = runReveal(os.Args[2], os.Stdout)
	default:
		err = fmt.Errorf("unknown check %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mappincheck:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}
