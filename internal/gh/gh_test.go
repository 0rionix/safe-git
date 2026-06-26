package gh

import "testing"

func TestParsePR_Flags(t *testing.T) {
	args := []string{"create", "--title", "fix: x", "--body", "hello", "--fill"}
	c := ParsePR(args)
	if c.Title != "fix: x" || !c.HasTitle {
		t.Errorf("title = %+v", c)
	}
	if c.Body != "hello" || !c.BodyResolved {
		t.Errorf("body = %+v", c)
	}
	if !c.Fill {
		t.Error("fill not detected")
	}
}

func TestParsePR_BodyFileEquals(t *testing.T) {
	c := ParsePR([]string{"--body-file=pr.md"})
	if c.BodyFile != "pr.md" || !c.HasBody {
		t.Errorf("bodyfile = %+v", c)
	}
	if c.BodyResolved {
		t.Error("body should not be resolved from a file path")
	}
}

func TestResolveBody_File(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/b.md"
	if err := writeFile(path, "## Summary\nx\n"); err != nil {
		t.Fatal(err)
	}
	c := ParsePR([]string{"--body-file", path})
	body, ok := c.ResolveBody()
	if !ok {
		t.Fatal("expected resolved body")
	}
	if body != "## Summary\nx\n" {
		t.Errorf("body = %q", body)
	}
}

func TestResolveBody_StdinUnresolved(t *testing.T) {
	c := ParsePR([]string{"--body-file", "-"})
	if _, ok := c.ResolveBody(); ok {
		t.Error("stdin body file should be unresolved")
	}
}
