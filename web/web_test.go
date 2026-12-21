package web

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestPages runs web/test where Node is installed: the amounts math of the recipe pages, and what the app keeps for
// opening offline.
func TestPages(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node isn't installed here")
	}
	// Go repeats its last answer unless a file this test opened has changed, and it can't see what Node opens.
	for _, pattern := range []string{"static/js/*.js", "static/sw.js", "test/*.js"} {
		files, _ := filepath.Glob(pattern)
		for _, f := range files {
			_, _ = os.ReadFile(f)
		}
	}
	if out, err := exec.Command(node, "--test", "test/amounts.test.js", "test/offline.test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
