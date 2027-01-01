package orchestrator

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"smith/internal/runtime"
	"smith/internal/sandbox"
	"smith/internal/session"
)

// Only bind full, literal assertions. Review maps other criteria separately.
var fileCriterion = regexp.MustCompile(`^([a-zA-Z0-9_./-]+) contains "([^"]+)"\.?$`)
var helpCriterion = regexp.MustCompile(`^Help shows the example [“"]([^"”]+)[”"] exactly once\.?$`)

type assertion struct {
	kind, path, want string
	before           int
}

func bind(c string) assertion {
	if m := fileCriterion.FindStringSubmatch(c); m != nil && fs.ValidPath(m[1]) && !strings.HasPrefix(m[1], ".") {
		return assertion{kind: "file", path: m[1], want: m[2]}
	}
	if m := helpCriterion.FindStringSubmatch(c); m != nil {
		return assertion{kind: "count", want: m[1]}
	}
	if strings.TrimSuffix(c, ".") == "Both -h and --help still print usage and exit successfully" {
		return assertion{kind: "usage", want: "Usage:"}
	}
	return assertion{}
}

func (a assertion) matches(text string) bool {
	if a.kind == "count" {
		return strings.Count(text, a.want) == 1
	}
	return a.want != "" && strings.Contains(text, a.want)
}

// Only the host chooses invocations. The reviewer can cite their results,
// never supply commands or turn an aggregate suite exit into an observation.
type cliGroup struct {
	linked bool
	args   [][]string
}

var cliChecks = []cliGroup{
	{false, [][]string{
		{"version", "--short"}, {"version"}, {"version", "extra"},
		{"version", "--short", "extra"}, {"--help"}, {"doctor"},
	}},
	{true, [][]string{{"version", "--short"}, {"version"}}},
}

func (g cliGroup) command(attempt, index int) (string, string) {
	id := fmt.Sprintf("%d-cli-%d", attempt, index+1)
	command := "smith " + strings.Join(g.args[index], " ")
	if g.linked {
		id = fmt.Sprintf("%d-linked-%d", attempt, index+1)
		command += " (go build -ldflags " + sandbox.LinkedFlags + ")"
	}
	return id, command
}

var testRequirement = regexp.MustCompile(`(?i)\btests?\b`)
var namedCommand = regexp.MustCompile(`(?i)\bsmith\s+([a-z][a-z-]*|--help)\b(?:(\s+--short)\b)?`)

// observedCommand returns the invocation matched by the host record.
func observedCommand(c session.Check, obs runtime.Observation, supported bool) string {
	if c.Observation == nil || *c.Observation != obs || c.Exit != obs.Exit {
		return ""
	}
	for _, group := range cliChecks {
		for i, args := range group.args {
			id, command := group.command(c.Attempt, i)
			if id != c.ID || command != c.Command {
				continue
			}
			want := 0
			if args[len(args)-1] == "extra" {
				want = 2
			}
			if supported && obs.Exit != want {
				return ""
			}
			return strings.Join(args, " ")
		}
	}
	return ""
}

func (r *run) observeCLI(ctx context.Context, attempt int, hash string) error {
	views, err := r.Sandbox.Capture(ctx, r.BaseCommit, hash)
	if err != nil {
		return err
	}
	for _, group := range cliChecks {
		results, err := views.Observe(ctx, group.linked, group.args)
		if err != nil {
			return err
		}
		if len(results) != len(group.args) {
			return fmt.Errorf("incomplete CLI observations")
		}
		for i, result := range results {
			if private.Match(result.Stdout) || private.Match(result.Stderr) {
				return fmt.Errorf("sensitive CLI output, inspect the candidate locally")
			}
			if !utf8.Valid(result.Stdout) || !utf8.Valid(result.Stderr) {
				return fmt.Errorf("invalid CLI observation encoding")
			}
			id, command := group.command(attempt, i)
			c := session.Check{
				ID: id, Command: command, Attempt: attempt, Fingerprint: hash, Exit: result.Exit,
				Observation: &runtime.Observation{CheckID: id, Exit: result.Exit, Stdout: string(result.Stdout), Stderr: string(result.Stderr)},
			}
			r.Checks = append(r.Checks, c)
			if err := r.Record("output", c); err != nil {
				return err
			}
		}
	}
	return nil
}

func missingCoverage(criteria []string, hash string) []session.Coverage {
	rows := make([]session.Coverage, len(criteria))
	for i, text := range criteria {
		rows[i] = session.Coverage{CriterionID: fmt.Sprintf("AC%d", i+1), Criterion: text, Fingerprint: hash, Outcome: "missing", PublicSummary: "Missing evidence"}
	}
	return rows
}

// coverage resolves references against host records. Literal and probe
// evidence retains precedence, including a failed or inconclusive check.
func (r *run) coverage(criteria []string, attempt int, hash string, claims []runtime.Claim) ([]session.Coverage, error) {
	rows := missingCoverage(criteria, hash)
	byID := make(map[string]*session.Coverage)
	counts := make(map[string]int)
	for i := range rows {
		byID[rows[i].CriterionID] = &rows[i]
		counts[rows[i].Criterion]++
	}
	checks := make(map[string]session.Check)
	for _, c := range r.Checks {
		if c.Attempt != attempt {
			continue
		}
		if c.ID == "" || c.Fingerprint != hash || checks[c.ID].ID != "" {
			return nil, fmt.Errorf("invalid or duplicate candidate check")
		}
		checks[c.ID] = c
	}
	open := make(map[string]bool)
	seen := make(map[string]bool)
	for _, e := range r.Evidence {
		row := byID[e.CriterionID]
		if row == nil || row.Criterion != e.Criterion {
			return nil, fmt.Errorf("evidence does not match the original criterion")
		}
		if seen[e.CriterionID] && (e.Kind != "count" && e.Kind != "usage") {
			return nil, fmt.Errorf("ambiguous evidence for %s", e.CriterionID)
		}
		seen[e.CriterionID] = true
		if e.Kind == "" && e.Observed == "no trusted assertion" && e.CheckID == "" && bind(e.Criterion).kind == "" {
			open[e.CriterionID] = counts[e.Criterion] == 1
			continue
		}
		if e.CheckID == "" {
			continue
		}
		c, ok := checks[e.CheckID]
		if !ok || slices.Contains(row.CheckIDs, c.ID) || c.Observation != nil ||
			(e.Kind != "probe" && e.Kind != bind(e.Criterion).kind) {
			return nil, fmt.Errorf("invalid evidence reference for %s", e.CriterionID)
		}
		row.CheckIDs = append(row.CheckIDs, c.ID)
		if e.Outcome == "verified" && !r.verifiedEvidence(e, c, attempt, hash, counts[e.Criterion]) {
			return nil, fmt.Errorf("invalid host evidence for %s", e.CriterionID)
		}
		if e.Outcome == "failed" {
			row.Outcome, row.PublicSummary = "contradicted", "Check contradicted the criterion"
		} else if e.Outcome == "verified" && c.Exit == 0 && (len(row.CheckIDs) == 1 || row.Outcome == "supported") {
			row.Outcome, row.PublicSummary = "supported", "Verified by host checks"
		} else if row.Outcome != "contradicted" {
			row.Outcome, row.PublicSummary = "missing", "Incomplete evidence"
		}
	}
	for i := range rows {
		row := &rows[i]
		a := bind(row.Criterion)
		if (a.kind == "count" || a.kind == "usage") && row.Outcome == "supported" &&
			!slices.Equal(row.CheckIDs, []string{fmt.Sprintf("%d--h", attempt), fmt.Sprintf("%d---help", attempt)}) {
			return nil, fmt.Errorf("incomplete help checks for %s", row.CriterionID)
		}
	}
	var invalid error
	claimCounts := make(map[string]int)
	for _, claim := range claims {
		claimCounts[claim.CriterionID]++
	}
	for _, claim := range claims {
		row := byID[claim.CriterionID]
		if row == nil || !open[claim.CriterionID] || claim.Fingerprint != hash || len(row.CheckIDs) != 0 || claimCounts[claim.CriterionID] != 1 {
			invalid = fmt.Errorf("unknown, duplicate or stale criterion mapping")
			continue
		}
		delete(open, claim.CriterionID)
		if claim.Outcome == "missing" && len(claim.Observations) == 0 {
			continue
		}
		if len(claim.Observations) == 0 || (claim.Outcome != "supported" && claim.Outcome != "contradicted") {
			invalid = fmt.Errorf("invalid observation claim for %s", row.CriterionID)
			continue
		}
		supported := claim.Outcome == "supported"
		if supported && testRequirement.MatchString(row.Criterion) {
			invalid = fmt.Errorf("CLI observations cannot establish test changes for %s", row.CriterionID)
			continue
		}
		commands := make(map[string]bool)
		for _, named := range namedCommand.FindAllStringSubmatch(row.Criterion, -1) {
			commands[strings.ToLower(strings.Join(strings.Fields(named[1]+named[2]), " "))] = false
		}
		var ids []string
		for _, obs := range claim.Observations {
			c, ok := checks[obs.CheckID]
			command := observedCommand(c, obs, supported)
			// A usage error can supplement an invocation but cannot
			// substitute for its normal output.
			form, extra := strings.CutSuffix(command, " extra")
			_, named := commands[form]
			_, parent := commands[strings.TrimSuffix(form, " --short")]
			relevant := len(commands) == 0 || named || extra && parent
			if !ok || slices.Contains(ids, obs.CheckID) || command == "" || supported && !relevant {
				invalid = fmt.Errorf("unverified observation for %s", row.CriterionID)
				ids = nil
				break
			}
			if named && !extra {
				commands[command] = true
			}
			ids = append(ids, c.ID)
		}
		for _, observed := range commands {
			if supported && !observed && len(ids) != 0 {
				invalid = fmt.Errorf("missing named command observation for %s", row.CriterionID)
				ids = nil
				break
			}
		}
		if len(ids) == 0 {
			continue
		}
		row.CheckIDs = ids
		row.Reviewed = true
		row.Outcome = claim.Outcome
		row.PublicSummary = "Reviewed CLI observations " + strings.Join(row.CheckIDs, ", ") + " (" + claim.Outcome + ")"
	}
	return rows, invalid
}

func (r *run) verifiedEvidence(e session.Evidence, c session.Check, attempt int, hash string, count int) bool {
	if c.Exit != 0 {
		return false
	}
	a := bind(e.Criterion)
	switch e.Kind {
	case "file":
		return e.Reference == a.path && e.Expected == a.want && e.After > e.Before &&
			c.Command == "read "+a.path && c.Diagnostic == "found "+a.want &&
			strings.HasPrefix(c.ID, fmt.Sprintf("%d-file-", attempt))
	case "count", "usage":
		return e.Expected == a.want && e.Reference == c.Command && a.matches(c.Diagnostic) &&
			!strings.HasPrefix(c.Diagnostic, "…")
	case "probe":
		return a.kind == "" && count == 1 && c.ID == fmt.Sprintf("%d-probe", attempt) &&
			e.Observed != "" && r.probeObservations(attempt, hash)[e.Criterion] == e.Observed
	}
	return false
}

// publication returns whether the candidate has complete proof. A valid
// comparison with gaps can reach a blocked draft. Unsafe changes stay local.
func (r *run) publication(attempt int, hash string) (complete bool, err error) {
	if slices.ContainsFunc(r.ChangedPaths, policyFile) {
		return false, fmt.Errorf("policy change requires human review")
	}
	if slices.ContainsFunc(r.ChangedPaths, protected) != (r.Regression != nil) {
		return false, fmt.Errorf("missing or unexpected test comparison")
	}
	if err := r.requireChecks(attempt, hash); err != nil {
		return false, err
	}
	p := r.Progress
	if r.Review == nil || r.Review.Fingerprint != hash || !r.currentReview(attempt, hash) ||
		p.Reviewer.Decision != r.Review.Decision || p.Blocker != "" ||
		(r.Review.Decision != "approve" && r.Review.Decision != "uncertain") {
		return false, fmt.Errorf("missing independent approval for the candidate")
	}
	for _, e := range r.Evidence {
		if e.Outcome != "verified" && (e.Outcome != "needs_review" || e.Observed != "no trusted assertion" || e.Kind != "" || e.CheckID != "") {
			return false, fmt.Errorf("unsafe evidence for %s", e.CriterionID)
		}
	}
	// Recompute on a copy so a failed recovery cannot overwrite saved proof.
	checked, report := *r, *r.Report
	checked.Report = &report
	if r.Regression != nil {
		reg := *r.Regression
		checked.Regression = &reg
	}
	if err := checked.reviewedCoverage(attempt, hash); err != nil {
		return false, err
	}
	if r.Regression != nil && (r.Regression.Verdict != "confirmed" || checked.Regression.Verdict != "confirmed") {
		return false, fmt.Errorf("test change requires human review")
	}
	if len(checked.Coverage) == 0 || len(checked.Coverage) != len(r.Coverage) {
		return false, fmt.Errorf("missing criterion coverage")
	}
	for i, row := range checked.Coverage {
		saved := r.Coverage[i]
		if row.Fingerprint != saved.Fingerprint || row.Criterion != saved.Criterion ||
			row.CriterionID != saved.CriterionID || row.Outcome != saved.Outcome || row.PublicSummary != saved.PublicSummary || row.Reviewed != saved.Reviewed ||
			!slices.Equal(row.CheckIDs, saved.CheckIDs) {
			return false, fmt.Errorf("invalid criterion coverage for %s", row.CriterionID)
		}
		if !slices.ContainsFunc(r.Evidence, func(e session.Evidence) bool { return e.CriterionID == row.CriterionID }) {
			return false, fmt.Errorf("missing evidence record for %s", row.CriterionID)
		}
		if row.Outcome != "supported" && row.Outcome != "missing" {
			return false, fmt.Errorf("contradicted criterion %s", row.CriterionID)
		}
	}
	complete = len(r.missingCriteria()) == 0
	if complete && r.Review.Decision != "approve" {
		return false, fmt.Errorf("unresolved independent review concern")
	}
	return complete, nil
}
