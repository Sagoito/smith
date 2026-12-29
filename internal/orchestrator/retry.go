package orchestrator

import (
	"fmt"
	"regexp"
	"strings"
)

type defect struct{ message string }

func (d defect) Error() string { return d.message }

var private = regexp.MustCompile(`(?i)(bearer\s+|(?:key|secret|token|password)\s*[=:]\s*)\S+`)

func checkFailure(check, detail string) error {
	msg := fmt.Sprintf("%s failed: %s", check, private.ReplaceAllString(detail, "[redacted]"))
	if infrastructureFailure(msg) != "" {
		return fmt.Errorf("infrastructure: %s", msg)
	}
	return defect{msg}
}

func infrastructureFailure(detail string) string {
	detail = strings.ToLower(detail)
	for _, service := range []string{"fetching vulnerabilities", "tls handshake timeout", "network is unreachable", "connection refused", "proxy unavailable", "no such host"} {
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
