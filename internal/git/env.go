package git

import "os"

// osEnviron is wrapped so tests can override environment resolution.
func osEnviron() []string {
	return os.Environ()
}
