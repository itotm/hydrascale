package namespaces

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points the resolv.conf files of the namespaces at a temporary directory, so that
// a run as root neither writes nor removes a file of /etc/netns.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hs-netns-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	NetnsConfigDir = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
