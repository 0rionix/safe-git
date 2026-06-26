package main

import (
	"os"

	"github.com/0rionix/safe-git/internal/app"
)

// sgh is a thin alias entrypoint. It must behave exactly like safe-gh.
func main() {
	os.Exit(app.RunGh(os.Args[1:], nil))
}
