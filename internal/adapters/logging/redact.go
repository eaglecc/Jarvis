package logging

import "regexp"

var secretPatterns = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{
		pattern:     regexp.MustCompile(`(?i)(\bbearer\s+)[A-Za-z0-9._~+/=-]+`),
		replacement: `${1}[REDACTED]`,
	},
	{
		pattern: regexp.MustCompile(
			`(?i)((?:authorization|cookie|set-cookie|api[_-]?key|access[_-]?token|x-api-key)\s*["']?\s*[:=]\s*["']?)([^"'&\s,;}]+)`,
		),
		replacement: `${1}[REDACTED]`,
	},
	{
		pattern:     regexp.MustCompile(`\b(?:sk|rk)-[A-Za-z0-9_-]{8,}\b`),
		replacement: `[REDACTED]`,
	},
	{
		pattern:     regexp.MustCompile(`\b(?:ghp_|github_pat_|xox[baprs]-)[A-Za-z0-9_-]{8,}\b`),
		replacement: `[REDACTED]`,
	},
	{
		pattern:     regexp.MustCompile(`\bAKIA[A-Z0-9]{12,}\b`),
		replacement: `[REDACTED]`,
	},
}

// Redact removes common credential representations before text is written to disk.
func Redact(value string) string {
	for _, secretPattern := range secretPatterns {
		value = secretPattern.pattern.ReplaceAllString(value, secretPattern.replacement)
	}
	return value
}
