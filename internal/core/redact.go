package core

import "regexp"

// secrets catches values hardcoded in ordinary source and logs, which the Sourcebot blocklist of file names misses.
var secrets = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`), "[redacted]"},
	// A key whose BEGIN line a log tail cut off; log lines may start with a timestamp.
	{regexp.MustCompile(`(?m)(?:^(?:\S+ )?[A-Za-z0-9+/=]+\r?\n)+(?:\S+ )?-----END [A-Z ]*PRIVATE KEY-----`), "[redacted]"},
	{regexp.MustCompile(`(?i)([\w.-]*(?:password|passwd|pwd|secret|token|key|credential)[\w.-]*["']?\s*(?::=|=>|[:=])\s*)(?:"[^"\n]*"|'[^'\n]*')`), `${1}"[redacted]"`},
	{regexp.MustCompile(`(?i)\b([\w.-]*(?:password|passwd|pwd|secret|token|key)[\w.-]*(?:[ \t]*=[ \t]*|:[ \t]*))[^\s"'=][^\s,;]*`), "${1}[redacted]"},
	{regexp.MustCompile(`(?i)(--?[\w.-]*(?:password|passwd|pwd|secret|token|key)[\w.-]*(?:[ \t]+|["']\s*,\s*))(?:"[^"\n]*"|'[^'\n]*'|[^\s"'-]\S*)`), "${1}[redacted]"},
	{regexp.MustCompile(`(?i)(authorization["']?\s*[:=]\s*["']?(?:(?:basic|bearer|digest|token)\s+)?)[^\s"',;]+`), "${1}[redacted]"},
	{regexp.MustCompile(`(?i)\b(bearer\s+)[\w.~+/=-]{16,}`), "${1}[redacted]"},
	{regexp.MustCompile(`(?i)([;"']\s*(?:password|pwd)\s*=\s*)[^;"'\n]+`), "${1}[redacted]"},
	{regexp.MustCompile(`(://[^:/\s"'@]*:)[^@/\s"']+@`), "${1}[redacted]@"},
	{regexp.MustCompile(`\b(?:AKIA[0-9A-Z]{16}|[sr]k_(?:live|test)_[0-9A-Za-z]{16,}|sk-[\w-]{20,}|gh[pousr]_[A-Za-z0-9]{36,}|xox[abprs]-[\w-]{10,}|AIza[\w-]{35}|eyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,})`), "[redacted]"},
}

func Redact(text string) string {
	for _, s := range secrets {
		text = s.re.ReplaceAllString(text, s.with)
	}
	return text
}
