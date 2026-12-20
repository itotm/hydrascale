// Package testhost keeps a test run away from the host that runs it.
// Only a TestMain function imports this package. The daemon never does.
package testhost

import (
	"fmt"
	"os"
	"path/filepath"

	"hydrascale/internal/namespaces"
)

// hostCommands are the commands that change the network of the host.
var hostCommands = []string{"ip", "iptables", "ip6tables", "nft", "sysctl"}

// Isolate points the resolv.conf files of the namespaces at a directory below dir, and it
// puts commands that only fail in front of PATH. A run as root on a host that runs the
// daemon otherwise changes the files, the routes, and the namespaces of the live tailnets.
// A run without root sees the same failures from the real commands.
func Isolate(dir string) error {
	namespaces.NetnsConfigDir = filepath.Join(dir, "netns")

	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", bin, err)
	}
	for _, name := range hostCommands {
		path := filepath.Join(bin, name)
		script := "#!/bin/sh\necho 'the test run blocks the command " + name + "' >&2\nexit 1\n"
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}
	return os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
