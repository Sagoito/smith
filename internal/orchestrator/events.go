package orchestrator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type testKey struct{ pkg, name string }
type testEvents map[testKey]string

// readEvents retains terminal events only after seeing the corresponding
// start. Package events have an empty test name.
func readEvents(data []byte) (testEvents, error) {
	events := testEvents{}
	for line := range bytes.Lines(data) {
		var e struct{ Action, Package, Test string }
		if json.Unmarshal(line, &e) != nil {
			return nil, fmt.Errorf("invalid Go test event")
		}
		if strings.HasPrefix(e.Action, "build-") {
			return nil, fmt.Errorf("test build failed")
		}
		if e.Package == "" {
			return nil, fmt.Errorf("invalid Go test event")
		}
		key := testKey{e.Package, e.Test}
		pkg := testKey{e.Package, ""}
		switch e.Action {
		case "start", "run":
			if events[key] != "" || (e.Action == "start") != (e.Test == "") || e.Test != "" && events[pkg] != "start" {
				return nil, fmt.Errorf("unexpected start for %v", key)
			}
			events[key] = e.Action
		case "pass", "fail", "skip":
			if events[pkg] != "start" || e.Test != "" && events[key] != "run" {
				return nil, fmt.Errorf("unexpected result for %v", key)
			}
			events[key] = e.Action
		case "output", "pause", "cont", "bench":
		default:
			return nil, fmt.Errorf("unsupported Go event %q", e.Action)
		}
	}
	if len(events) == 0 {
		return nil, fmt.Errorf("no Go test events")
	}
	for key, result := range events {
		if result == "run" || result == "start" {
			return nil, fmt.Errorf("incomplete test %v", key)
		}
	}
	return events, nil
}

func (events testEvents) count() int {
	n := 0
	for key := range events {
		if key.name != "" {
			n++
		}
	}
	return n
}

func (events testEvents) original(exit int) error {
	if exit != 0 || events.count() == 0 {
		return fmt.Errorf("original suite did not produce a successful named run")
	}
	passed := false
	for key, result := range events {
		if key.name != "" && result == "pass" {
			passed = true
		}
		if result == "fail" {
			return fmt.Errorf("failure in %v", key)
		}
	}
	if !passed {
		return fmt.Errorf("no original test passed")
	}
	return nil
}

// added checks each selected test and each child. A failed test says
// nothing about the cause, which still needs independent evidence.
func (events testEvents) added(names []string, base bool, exit int) error {
	want, code := "pass", 0
	if base {
		want, code = "fail", 1
	}
	if exit != code {
		return fmt.Errorf("expected exit %d, observed %d", code, exit)
	}
	var pkg string
	for k, result := range events {
		if k.name == "" {
			if pkg != "" || result != want {
				return fmt.Errorf("unexpected package outcome %v %s", k, result)
			}
			pkg = k.pkg
			continue
		}
		if result == "skip" || !base && result != "pass" {
			return fmt.Errorf("%s ended with %s", k.name, result)
		}
	}
	for _, name := range names {
		if events[testKey{pkg, name}] != want {
			return fmt.Errorf("expected %s to %s", name, want)
		}
	}
	for key := range events {
		if key.name == "" {
			continue
		}
		parent, _, _ := strings.Cut(key.name, "/")
		if !slices.Contains(names, parent) || events[testKey{pkg, parent}] != want {
			return fmt.Errorf("unmatched test %s", key.name)
		}
	}
	return nil
}

func compareEvents(before, after testEvents, added bool) error {
	if maps.EqualFunc(before, after, func(a, b string) bool { return added || a == b }) {
		return nil
	}
	for k, old := range before {
		if next := after[k]; next == "" || !added && old != next {
			return fmt.Errorf("changed or missing result for %s %s", k.pkg, k.name)
		}
	}
	return fmt.Errorf("unexpected additional test events")
}
