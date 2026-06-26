package main

import (
	"os"

	"github.com/0rionix/safe-git/internal/app"
)

// sgit is a thin alias entrypoint. It must behave exactly like safe-git.
func main() {
	os.Exit(app.RunGit(os.Args[1:], nil))
}
