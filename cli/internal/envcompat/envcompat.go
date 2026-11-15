// Package envcompat reads the CLI's environment variables under their current
// GSKNORA_ prefix, falling back to the WEKNORA_ prefix used before the CLI was
// renamed, so existing scripts and CI settings keep working.
package envcompat

import (
	"os"
	"strings"
)

// Getenv returns GSKNORA_<name>, or WEKNORA_<name> when the first is unset or empty.
// name may be given with or without either prefix.
func Getenv(name string) string {
	v, _ := Lookup(name)
	return v
}

// Lookup is Getenv that also reports whether one of the two variables is set.
func Lookup(name string) (string, bool) {
	name = strings.TrimPrefix(strings.TrimPrefix(name, "GSKNORA_"), "WEKNORA_")
	if v, ok := os.LookupEnv("GSKNORA_" + name); ok && v != "" {
		return v, true
	}
	if v, ok := os.LookupEnv("WEKNORA_" + name); ok {
		return v, true
	}
	return os.LookupEnv("GSKNORA_" + name)
}
