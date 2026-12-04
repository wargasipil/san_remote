// Command san_remote is San Remote's browser bridge on the command line.
// `san_remote serve` is the server the San Remote extension
// (extension/ in this repository) attaches to; the other commands,
// and `san_remote mcp` for Claude, send it JavaScript to run in a tab and
// tab commands. The site commands (X, Threads, ...) are San Remote Apps'
// `san_remote_apps`, which has these commands too.
//
//	san_remote serve
//	san_remote tabs
//	san_remote exec 'return document.title'
//	san_remote mcp
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/wargasipil/san_remote/cli/commands"
)

// version is stamped at build time (build.ps1, build.sh). A binary from
// `go install github.com/wargasipil/san_remote/cli/cmd/san_remote@v0.1.0`
// has no stamp and reports its module version instead.
var version = ""

// versionOf is the stamp, else the module version Go recorded in the
// binary, else "dev" (a plain go build or go run).
func versionOf(stamped string, info *debug.BuildInfo, ok bool) string {
	if stamped != "" {
		return stamped
	}
	if ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := root(os.Stdin, os.Stdout).Run(ctx, os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "san_remote: %v\n", err)
		os.Exit(1)
	}
}

func root(in io.Reader, out io.Writer) *cli.Command {
	info, ok := debug.ReadBuildInfo()
	version := versionOf(version, info, ok)
	return &cli.Command{
		Name:     "san_remote",
		Usage:    "run JavaScript in your own browser through the San Remote extension",
		Version:  version,
		Reader:   in,
		Writer:   out,
		Flags:    commands.Flags(),
		Commands: commands.Commands(commands.Options{Version: version}),
	}
}
