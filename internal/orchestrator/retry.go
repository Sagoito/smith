package orchestrator

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

type defect struct{ message string }

func (d defect) Error() string { return d.message }

const secretValue = `(?:"(?:\\[^\r\n]|[^"\\\r\n])*"|'(?:\\[^\r\n]|[^'\\\r\n])*'|\S+)`

var private = regexp.MustCompile(`(?i)(?:[\w-]*(?:key|secret|token|password|authorization|credential)["']?\s*[=:]\s*|--(?:token|password|secret|api-key)\s+)(?:(?:bearer|basic|token)\s+)?` + secretValue +
	`|(?:bearer|basic)\s+\S+|https?://[^/\s@]+@|gh[pousr]_[a-z0-9_]+|github_pat_[a-z0-9_]+`)

func redact(s string) string {
	return private.ReplaceAllString(s, "[redacted]")
}

// Keep the command and leading location even when the error is long.
// Redact the complete input before truncation can drop a credential label.
func diagnostic(detail string) string {
	s := redact(detail)
	if len(s) <= 1024 {
		return s
	}
	end := 1024
	for !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end] + "…"
}

func checkFailure(check, detail string) error {
	if cause := infrastructureFailure(detail); cause != "" {
		return fmt.Errorf("%s failed: %s", check, cause)
	}
	return defect{fmt.Sprintf("%s failed: %s", redact(check), diagnostic(detail))}
}

func infrastructureFailure(detail string) string {
	detail = strings.ToLower(detail)
	for _, service := range []string{"fetching vulnerabilities", "tls handshake timeout", "network is unreachable", "connection refused", "proxy unavailable", "no such host", "service unavailable", "connection reset by peer"} {
		if strings.Contains(detail, service) {
			return "required service unavailable, check the runner network and caches"
		}
	}
	for _, runner := range []string{"no such file or directory", "command not found", ": not found", "permission denied", "no space left on device", "no rule to make target", "error 127", "error 126"} {
		if strings.Contains(detail, runner) {
			return "runner failure, check tools, permissions and workspace capacity"
		}
	}
	return ""
}
