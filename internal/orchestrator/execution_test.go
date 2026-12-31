package orchestrator

import (
	"maps"
	"strings"
	"testing"
)

func TestReadEvents(t *testing.T) {
	const start = "{\"Package\":\"p\",\"Action\":\"start\"}\n"
	const run = "{\"Package\":\"p\",\"Test\":\"TestA\",\"Action\":\"run\"}\n"
	const pass = "{\"Package\":\"p\",\"Test\":\"TestA\",\"Action\":\"pass\"}\n"
	const done = "{\"Package\":\"p\",\"Action\":\"pass\"}\n"
	for _, input := range []string{"", "garbage", start + run, start + run + done, start + pass + done, start + run + pass + pass + done, run + pass + done, start + run + pass + done + done, `{"Action":"build-fail"}`} {
		if _, err := readEvents([]byte(input)); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	events, err := readEvents([]byte(start + run + pass + done))
	if err != nil || events.original(0) != nil || events.count() != 1 {
		t.Fatalf("events %v, error %v", events, err)
	}
}

func TestCompareTests(t *testing.T) {
	names := []string{"TestNew"}
	parent := testKey{"p", "TestNew"}
	child := testKey{"p", "TestNew/a"}
	pkg := testKey{"p", ""}
	green := testEvents{pkg: "pass", parent: "pass", child: "pass"}
	red := testEvents{pkg: "fail", parent: "fail", child: "fail"}
	if red.selected(names, true, 1) != nil || green.selected(names, false, 0) != nil || compareEvents(red, green, true) != nil {
		t.Fatal("missing red or green observation")
	}
	if green.selected(names, true, 0) == nil || red.selected(names, false, 1) == nil || red.original(1) == nil || green.selected([]string{"TestOther"}, false, 0) == nil {
		t.Fatal("accepted incorrect outcome")
	}
	for _, key := range []testKey{parent, child, pkg} {
		for _, result := range []string{"skip", "fail", ""} {
			changed := maps.Clone(green)
			if result == "" {
				delete(changed, key)
			} else {
				changed[key] = result
			}
			if compareEvents(green, changed, false) == nil {
				t.Errorf("ignored %v changed to %q", key, result)
			}
			if changed.selected(names, false, 0) == nil && compareEvents(red, changed, true) == nil {
				t.Errorf("credited %v changed to %q", key, result)
			}
		}
	}
	skipped := maps.Clone(red)
	skipped[child] = "skip"
	if skipped.selected(names, true, 1) == nil {
		t.Fatal("accepted skipped base child")
	}
}

func TestEditedOutcomes(t *testing.T) {
	pkg := testKey{"demo", ""}
	parent := testKey{"demo", "TestDoctor"}
	child := testKey{"demo", "TestDoctor/optional"}
	other := testKey{"demo", "TestDoctor/required"}
	original := testEvents{pkg: "pass", parent: "pass", child: "pass", other: "pass"}
	revised := testEvents{pkg: "fail", parent: "fail", child: "fail", other: "pass"}
	names := []string{"TestDoctor"}
	reversed, err := originalChanges(original, revised, names, 1)
	if err != nil {
		t.Fatalf("reversed expectation got %v, %v, want matching failure", reversed, err)
	}
	if err := matchFailures(original, reversed, revised, names); err != nil {
		t.Fatalf("matching failures got %v, want success", err)
	}
	original[testKey{"other", "TestDoctor"}] = "pass"
	if err := matchFailures(original, nil, revised, names); err != nil {
		t.Fatalf("new assertion with unchanged original suite got %v, want success", err)
	}
	for _, invalid := range []testEvents{
		{pkg: "fail", parent: "fail", child: "pass", other: "fail"},
		{pkg: "fail", parent: "fail", child: "fail"},
		{pkg: "fail", parent: "fail", child: "fail", other: "fail"},
	} {
		if err := matchFailures(original, reversed, invalid, names); err == nil {
			t.Errorf("accepted changed or missing coverage %v", invalid)
		}
	}
	if _, err := originalChanges(original, revised, nil, 1); err == nil {
		t.Error("accepted a failure in an unedited test")
	}
}

func TestFailureOutput(t *testing.T) {
	events := testEvents{{"demo", "TestMissing"}: "fail", {"demo", "TestOther"}: "pass"}
	out := []byte(`{"Action":"output","Package":"demo","Test":"TestMissing","Output":"  demo_test.go:2: missing tool\n"}
{"Action":"output","Package":"demo","Test":"TestMissing","OutputType":"frame","Output":"FAIL"}
{"Action":"output","Package":"demo","Test":"TestOther","Output":"` + strings.Repeat("x", 4096) + `"}`)
	if got := failureOutput(out, events, "warning"); got != "demo/TestMissing: demo_test.go:2: missing tool" {
		t.Fatal(got)
	}
	if got := failureOutput(nil, events, "warning"); got != "warning" {
		t.Fatal(got)
	}
}
