package codex

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"smith/internal/process"
	"smith/internal/runtime"
)

//go:embed schemas/result.json
var schema []byte

//go:embed schemas/assessment.json
var assessmentSchema []byte

//go:embed schemas/review.json
var reviewSchema []byte

type Adapter struct{}

func (Adapter) RunStep(ctx context.Context, dir, stage, model, mode, prompt string) (runtime.Result, error) {
	var r runtime.Result
	tmp, err := os.MkdirTemp(dir, "codex-")
	if err != nil {
		return r, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	spec, last := filepath.Join(tmp, "schema.json"), filepath.Join(tmp, "result.json")
	contract := schema
	switch stage {
	case "assessment":
		contract = assessmentSchema
	case "review":
		contract = reviewSchema
	}
	if err = os.WriteFile(spec, contract, 0600); err != nil {
		return r, err
	}
	out, err := process.Exec(ctx, prompt, "codex", "-a", "never", "exec", "--ignore-user-config", "--ephemeral", "--json", "-m", model, "--sandbox", mode, "--output-schema", spec, "-o", last, "-")
	var failure string
	for line := range bytes.Lines(out) {
		var e struct {
			Type    string
			Usage   map[string]int64
			Message string
		}
		if json.Unmarshal(line, &e) != nil {
			return r, fmt.Errorf("invalid Codex event")
		}
		switch e.Type {
		case "turn.completed":
			r.Tokens = e.Usage
		case "turn.failed":
			failure = "turn failed"
		case "error":
			failure = e.Message
		}
	}
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && failure == "" {
			failure = strings.TrimSpace(string(exit.Stderr))
		}
		return r, fmt.Errorf("codex %s: %w %.300s", model, err, failure)
	}
	if failure != "" {
		return r, fmt.Errorf("codex %s: %.300s", model, failure)
	}
	b, err := os.ReadFile(last)
	if err != nil {
		return r, err
	}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&r) != nil {
		if stage == "assessment" {
			return r, fmt.Errorf("invalid assessment plan or response, check the base_commit, files, interfaces, risks and test_plan fields")
		}
		return r, fmt.Errorf("invalid Codex result")
	}
	if stage == "review" {
		var fields map[string]json.RawMessage
		if json.Unmarshal(b, &fields) != nil || len(fields) != 4 || fields["tests"] == nil || r.Claims == nil || strings.TrimSpace(r.Reason) == "" || (r.Decision != "approve" && r.Decision != "reject" && r.Decision != "uncertain") {
			return r, fmt.Errorf("invalid review response")
		}
		return r, nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil {
		return r, fmt.Errorf("invalid Codex result")
	}
	for _, key := range []string{"decision", "question", "proposal", "reason", "summary", "verification"} {
		if fields[key] == nil || string(fields[key]) == "null" {
			return r, fmt.Errorf("missing result field %s", key)
		}
	}
	if stage == "assessment" {
		if len(fields) != 7 || fields["plan"] == nil {
			return r, fmt.Errorf("assessment must include a plan or null")
		}
	} else if len(fields) != 6 {
		return r, fmt.Errorf("unexpected implementation fields")
	}
	return r, nil
}
