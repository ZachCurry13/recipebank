package web

import (
	"os/exec"
	"testing"
)

// TestAmounts runs web/test, the amounts math of the recipe pages, where Node is installed.
func TestAmounts(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node isn't installed here")
	}
	if out, err := exec.Command(node, "--test", "test/amounts.test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
