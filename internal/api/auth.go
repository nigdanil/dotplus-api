package api

import (
	"strings"
)

// ParseAPIKeys parses env-style key lists.
// Supported formats (comma/space/newline separated):
//   - user:token
//   - user=token
//   - token (user will be auto-assigned as key1, key2...)
//
// It returns a map token -> user.
func ParseAPIKeys(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]string{}
	}

	parts := splitList(raw)
	out := make(map[string]string, len(parts))
	autoN := 1
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		var user, token string
		if i := strings.IndexAny(p, "=:"); i >= 0 {
			left := strings.TrimSpace(p[:i])
			right := strings.TrimSpace(p[i+1:])
			if left != "" && right != "" {
				user = left
				token = right
			}
		}
		if token == "" {
			// token only
			token = p
			user = "key" + itoa(autoN)
			autoN++
		}
		out[token] = user
	}
	return out
}

func splitList(raw string) []string {
	// allow commas, semicolons, newlines, and spaces
	repl := strings.NewReplacer(";", ",", "\n", ",", "\t", ",", " ", ",")
	raw = repl.Replace(raw)
	chunks := strings.Split(raw, ",")
	res := make([]string, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c != "" {
			res = append(res, c)
		}
	}
	return res
}

func itoa(i int) string {
	// tiny int -> string without extra imports
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var b [32]byte
	n := len(b)
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		n--
		b[n] = '-'
	}
	return string(b[n:])
}
