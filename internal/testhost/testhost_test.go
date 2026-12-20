package testhost

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"hydrascale/internal/namespaces"
)

func TestIsolateBlocksTheHostCommandsAndMovesTheNamespaceFiles(t *testing.T) {
	// t.Setenv restores PATH when the test ends.
	t.Setenv("PATH", os.Getenv("PATH"))
	previous := namespaces.NetnsConfigDir
	t.Cleanup(func() { namespaces.NetnsConfigDir = previous })

	dir := t.TempDir()
	if err := Isolate(dir); err != nil {
		t.Fatalf("Isolate: %v", err)
	}

	for _, name := range hostCommands {
		path, err := exec.LookPath(name)
		if err != nil || path != filepath.Join(dir, "bin", name) {
			t.Errorf("LookPath(%s) = %q, %v, want the blocked command", name, path, err)
		}
		if err := exec.Command(name).Run(); err == nil {
			t.Errorf("%s succeeded, want a failure", name)
		}
	}
	if err := namespaces.WriteNamespaceResolvConf("ns-alpha"); err != nil {
		t.Fatalf("WriteNamespaceResolvConf: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "netns", "ns-alpha", "resolv.conf")); err != nil {
		t.Errorf("the file is not in the temporary directory: %v", err)
	}
}
