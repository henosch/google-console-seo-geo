package crawler

import "regexp"

var codeSamplePattern = regexp.MustCompile(`(?is)<(pre|code|textarea|xmp)\b[^>]*>.*?</(pre|code|textarea|xmp)\s*>`)

// WithoutCodeSamples removes <pre>, <code>, <textarea> and <xmp> blocks from
// HTML. Pages that show tracking or ad snippets as examples (tutorials, rule
// docs) do not run them, so detectors must not see them.
func WithoutCodeSamples(html string) string {
	return codeSamplePattern.ReplaceAllString(html, "")
}
