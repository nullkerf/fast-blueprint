package scaffold

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
)

// secretKeys are the .env keys whose example values get replaced with
// generated secrets when materializing a real .env for local dev.
var secretKeys = map[string]bool{
	"AUTH_SECRET":       true,
	"API_KEY":           true,
	"POSTGRES_PASSWORD": true,
	"REDIS_PASSWORD":    true,
}

// randomHex returns n random bytes hex-encoded.
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err)) // unreachable on any sane OS
	}
	return hex.EncodeToString(b)
}

// MaterializeEnv turns rendered .env.example content into a real .env:
// keys in secretKeys get fresh random values, everything else is kept.
// DATABASE_URL and REDIS_URL referencing generated passwords are rewritten
// via ${VAR}-style occurrences of the literal example password "changeme".
func MaterializeEnv(example []byte) []byte {
	generated := map[string]string{}
	var out []string
	for _, line := range strings.Split(string(example), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, line)
			continue
		}
		key, _, found := strings.Cut(trimmed, "=")
		if found && secretKeys[key] {
			val := randomHex(24)
			generated[key] = val
			out = append(out, key+"="+val)
			continue
		}
		out = append(out, line)
	}
	// Second pass: URLs embedding the placeholder password pick up the
	// generated one so compose + app agree.
	joined := strings.Join(out, "\n")
	if pw, ok := generated["POSTGRES_PASSWORD"]; ok {
		joined = strings.ReplaceAll(joined, ":changeme@", ":"+pw+"@")
	}
	if pw, ok := generated["REDIS_PASSWORD"]; ok {
		joined = strings.ReplaceAll(joined, ":changeme-redis@", ":"+pw+"@")
	}
	return []byte(joined)
}
