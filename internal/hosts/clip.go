package hosts

// Limits for what other hosts say.

import "strings"

// clip never leaves half a character behind, which PostgreSQL would refuse to store.
func clip(text string, limit int) string {
	return strings.ToValidUTF8(text[:min(len(text), limit)], "")
}
