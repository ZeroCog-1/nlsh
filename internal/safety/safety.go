package safety

import (
	"regexp"
	"strings"
)

// Risk represents how dangerous a command looks.
type Risk int

const (
	RiskLow Risk = iota
	RiskMedium
	RiskHigh
)

func (r Risk) String() string {
	switch r {
	case RiskHigh:
		return "HIGH"
	case RiskMedium:
		return "MEDIUM"
	default:
		return "LOW"
	}
}

// highRiskPatterns catch commands that can cause irreversible damage.
var highRiskPatterns = []*regexp.Regexp{
	regexp.MustCompile(`rm\s+-[a-zA-Z]*r[a-zA-Z]*f`),   // rm -rf, rm -fr, etc.
	regexp.MustCompile(`rm\s+-[a-zA-Z]*f[a-zA-Z]*r`),
	regexp.MustCompile(`:\(\)\s*\{\s*:\s*\|\s*:\s*&\s*\}\s*;\s*:`), // fork bomb
	regexp.MustCompile(`\bdd\s+if=`),
	regexp.MustCompile(`\bmkfs`),
	regexp.MustCompile(`\bshred\b`),
	regexp.MustCompile(`>\s*/dev/(sd|nvme|disk)`),
	regexp.MustCompile(`\bdiskutil\s+(erase|partition)`),
	regexp.MustCompile(`curl[^\n]*\|\s*(sudo\s+)?(sh|bash|zsh)`),
	regexp.MustCompile(`wget[^\n]*\|\s*(sudo\s+)?(sh|bash|zsh)`),
	regexp.MustCompile(`chmod\s+-R\s+777\s+/`),
	regexp.MustCompile(`chown\s+-R\s+.*\s+/`),
	regexp.MustCompile(`\bsudo\s+rm\b`),
	regexp.MustCompile(`>\s*/etc/`),
	regexp.MustCompile(`\bgit\s+push\s+.*--force`),
	regexp.MustCompile(`\bgit\s+reset\s+--hard`),
	regexp.MustCompile(`\bdrop\s+(table|database)\b`),
}

// mediumRiskPatterns catch commands worth a second look but not usually catastrophic.
var mediumRiskPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\brm\b`),
	regexp.MustCompile(`\bmv\b.*\*`),
	regexp.MustCompile(`\bkill(all)?\b`),
	regexp.MustCompile(`\bsudo\b`),
	regexp.MustCompile(`\bgit\s+clean\b`),
	regexp.MustCompile(`\btruncate\b`),
	regexp.MustCompile(`>\s*[^&]`), // output redirection can overwrite files
}

// Assess returns a risk level for a shell command string.
func Assess(cmd string) Risk {
	c := strings.TrimSpace(cmd)
	for _, p := range highRiskPatterns {
		if p.MatchString(c) {
			return RiskHigh
		}
	}
	for _, p := range mediumRiskPatterns {
		if p.MatchString(c) {
			return RiskMedium
		}
	}
	return RiskLow
}
