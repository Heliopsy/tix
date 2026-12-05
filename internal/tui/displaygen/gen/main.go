// SPDX-License-Identifier: AGPL-3.0-or-later

// Command gen writes the terminal interface's display service. Run it with
// `go generate ./internal/tui`.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/heliopsy/tix/internal/tui/displaygen"
)

func main() {
	root := flag.String("root", ".", "module root")
	flag.Parse()
	src, err := displaygen.Source()
	if err == nil {
		err = os.WriteFile(filepath.Join(*root, displaygen.File), src, 0o644) // #nosec G306 -- a source file in the repository
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "displaygen:", err)
		os.Exit(1)
	}
}
