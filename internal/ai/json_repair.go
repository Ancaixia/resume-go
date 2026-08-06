package ai

import (
	"bytes"
	"encoding/json"
	"strings"
)

// ExtractJSON repairs common AI JSON issues and returns a parseable JSON
// string. It handles:
//   - Markdown code fences (```json ... ``` or ``` ... ```)
//   - Leading/trailing prose around the JSON object
//   - Trailing commas before } or ]
//   - Single quotes used instead of double quotes (best-effort)
//   - ASCII-only smart quotes replaced with straight quotes
func ExtractJSON(raw string) string {
	s := raw

	// 1. Strip Markdown code fences.
	s = stripCodeFences(s)

	// 2. Keep only the first {...} (or [...] if that is the outermost).
	s = extractBracketed(s)
	if s == "" {
		return raw
	}

	// 3. Normalise quotes.
	s = normaliseQuotes(s)

	// 4. Remove trailing commas before closing brackets (and empty entries).
	s = removeTrailingCommas(s)

	// 5. Collapse all whitespace-driven nothingness.
	return compact(s)
}

func stripCodeFences(s string) string {
	// Remove a leading ``` or ```json and a trailing ```.
	start := indexOf(s, "```")
	if start == -1 {
		return s
	}
	// Find the closing fence.
	rest := s[start+3:]
	end := indexOf(rest, "```")
	if end == -1 {
		// No closing fence: drop the opening fence tag and take the rest.
		// Skip the optional language tag on the same line.
		if nl := indexOf(rest, "\n"); nl != -1 {
			return rest[nl+1:]
		}
		return rest
	}
	inner := rest[:end]
	// Drop the language tag line if present (```json\n...).
	if nl := indexOf(inner, "\n"); nl != -1 {
		firstLine := inner[:nl]
		if isLangTag(firstLine) {
			inner = inner[nl+1:]
		}
	}
	return inner
}

func isLangTag(line string) bool {
	line = trimSpace(line)
	if line == "" {
		return false
	}
	for _, r := range line {
		if !isLatinLetter(r) {
			return false
		}
	}
	return len(line) <= 12
}

func isLatinLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// extractBracketed returns the substring from the first opening bracket to its
// matching closing bracket. Supports nested {} and [].
func extractBracketed(s string) string {
	open := indexOfAny(s, "{[")
	if open == -1 {
		return ""
	}
	openRune := rune(s[open])
	closeRune := rune('}')
	if openRune == '[' {
		closeRune = ']'
	}
	depth := 0
	inStr := false
	esc := false
	for i := open; i < len(s); i++ {
		c := s[i]
		if esc {
			esc = false
			continue
		}
		if inStr {
			if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case byte(openRune):
			depth++
		case byte(closeRune):
			depth--
			if depth == 0 {
				return s[open : i+1]
			}
		}
	}
	return ""
}

// normaliseQuotes fixes quote issues in a JSON document:
//   - Replaces curly/smart quotes with straight ones.
//   - If the document is fully single-quoted JSON (no double quotes used as
//     string delimiters), converts the single-quote delimiters to double
//     quotes, correctly skipping escaped single quotes inside strings.
func normaliseQuotes(s string) string {
	// Replace curly quotes with straight ones first.
	s = strings.NewReplacer("“", "\"", "”", "\"", "‘", "'", "’", "'").Replace(s)
	return convertSingleQuotedJSON(s)
}

// convertSingleQuotedJSON converts a JSON object/array that uses single quotes
// as string delimiters into valid double-quoted JSON. It only triggers when no
// double-quote string delimiters are present, to avoid corrupting mixed text.
func convertSingleQuotedJSON(s string) string {
	if !strings.Contains(s, "'") {
		return s
	}
	// If double quotes already delimit strings, leave it alone.
	if strings.Contains(s, "\"") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	inStr := false
	esc := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if esc {
			b.WriteByte(c)
			esc = false
			continue
		}
		if c == '\\' {
			b.WriteByte(c)
			esc = true
			continue
		}
		if c == '\'' {
			if inStr {
				// Closing quote — peek next non-space char.
				j := i + 1
				for j < len(s) && (s[j] == ' ' || s[j] == '\n' || s[j] == '\t' || s[j] == '\r') {
					j++
				}
				if j >= len(s) || s[j] == ',' || s[j] == ']' || s[j] == '}' || s[j] == ':' || s[j] == '\n' {
					inStr = false
					b.WriteByte('"')
					continue
				}
				// Otherwise it's an apostrophe inside the string.
				b.WriteByte('\'')
				continue
			}
			// Opening quote.
			inStr = true
			b.WriteByte('"')
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// removeTrailingCommas deletes commas that appear immediately before a closing
// bracket, and also stray double commas.
func removeTrailingCommas(s string) string {
	out := make([]byte, 0, len(s))
	inStr := false
	esc := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if esc {
			out = append(out, c)
			esc = false
			continue
		}
		if inStr {
			if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			out = append(out, c)
			continue
		}
		if c == '"' {
			inStr = true
			out = append(out, c)
			continue
		}
		if c == ',' {
			// Look ahead for the next non-space token.
			j := i + 1
			for j < len(s) && (s[j] == ' ' || s[j] == '\n' || s[j] == '\t' || s[j] == '\r') {
				j++
			}
			if j < len(s) && (s[j] == '}' || s[j] == ']') {
				// Skip this comma entirely.
				continue
			}
		}
		out = append(out, c)
	}
	return string(out)
}

func compact(s string) string {
	return trimSpace(s)
}

// jsonUnmarshalStrict unmarshals into v and errors on unknown/duplicate fields
// is not enforced here; we only require valid JSON that fits the struct.
func jsonUnmarshalStrict(data []byte, v interface{}) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// ---- tiny string helpers (avoid importing strings repeatedly in hot paths) ----

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func indexOfAny(s, set string) int {
	for i := 0; i < len(s); i++ {
		for j := 0; j < len(set); j++ {
			if s[i] == set[j] {
				return i
			}
		}
	}
	return -1
}

func trimSpace(s string) string {
	start := 0
	for start < len(s) && isSpace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\t' || b == '\r'
}
