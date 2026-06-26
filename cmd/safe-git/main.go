package main

import (
	"os"

	"github.com/0rionix/safe-git/internal/app"
)

func main() {
	os.Exit(app.RunGit(os.Args[1:], nil))
}
