package main

import (
	"os"

	"github.com/0rionix/safe-git/internal/app"
)

func main() {
	os.Exit(app.RunGh(os.Args[1:], nil))
}
