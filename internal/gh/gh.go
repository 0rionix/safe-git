package gh

import (
	"os"
	"strings"
)

// PRContext holds the resolved title and body for a PR command.
type PRContext struct {
	Title        string
	Body         string
	HasTitle     bool
	HasBody      bool
	BodyResolved bool
	Fill         bool
	BodyFile     string
}

// ParsePR inspects gh pr arguments and extracts title/body metadata without
// modifying the arguments that will be forwarded to gh.
func ParsePR(args []string) PRContext {
	ctx := PRContext{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--title" && i+1 < len(args):
			ctx.Title = args[i+1]
			ctx.HasTitle = true
			i++
		case strings.HasPrefix(a, "--title="):
			ctx.Title = strings.TrimPrefix(a, "--title=")
			ctx.HasTitle = true
		case a == "--body" && i+1 < len(args):
			ctx.Body = args[i+1]
			ctx.HasBody = true
			ctx.BodyResolved = true
			i++
		case strings.HasPrefix(a, "--body="):
			ctx.Body = strings.TrimPrefix(a, "--body=")
			ctx.HasBody = true
			ctx.BodyResolved = true
		case a == "--body-file" && i+1 < len(args):
			ctx.BodyFile = args[i+1]
			ctx.HasBody = true
			i++
		case strings.HasPrefix(a, "--body-file="):
			ctx.BodyFile = strings.TrimPrefix(a, "--body-file=")
			ctx.HasBody = true
		case a == "--fill", a == "--fill-first", a == "--fill-verbose":
			ctx.Fill = true
		}
	}
	return ctx
}

// ResolveBody reads the body from --body-file when set. Returns the body and
// whether it could be resolved. A body-file of "-" means stdin and is treated
// as unresolved so the caller can warn the user.
func (c PRContext) ResolveBody() (string, bool) {
	if c.BodyFile == "" {
		return c.Body, c.BodyResolved
	}
	if c.BodyFile == "-" {
		return "", false
	}
	data, err := os.ReadFile(c.BodyFile)
	if err != nil {
		return "", false
	}
	return string(data), true
}
