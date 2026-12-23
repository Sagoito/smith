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
	for _, infra := range []string{"fetching vulnerabilities", "no such file or directory", "command not found", "TLS handshake timeout", "permission denied", "network is unreachable"} {
		if strings.Contains(msg, infra) {
			return fmt.Errorf("infrastructure: %s", msg)
		}
	}
	return defect{msg}
}
