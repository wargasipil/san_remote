package main

import (
	"bytes"
	"context"
	"runtime/debug"
	"strings"
	"testing"
)

// The stamp wins; without one, a `go install ...@v0.1.0` binary reports its
// module version, and a local build "dev".
func TestVersionOf(t *testing.T) {
	mod := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	for _, c := range []struct {
		name    string
		stamped string
		info    *debug.BuildInfo
		ok      bool
		want    string
	}{
		{"stamped", "2026.12.04-1500", mod("v0.1.0"), true, "2026.12.04-1500"},
		{"go install", "", mod("v0.1.0"), true, "v0.1.0"},
		{"local build", "", mod("(devel)"), true, "dev"},
		{"no version", "", mod(""), true, "dev"},
		{"no build info", "", nil, false, "dev"},
	} {
		if got := versionOf(c.stamped, c.info, c.ok); got != c.want {
			t.Errorf("%s: versionOf = %q, want %q", c.name, got, c.want)
		}
	}
	// The command reports it: never an empty version.
	if v := root(strings.NewReader(""), &bytes.Buffer{}).Version; v == "" {
		t.Error("root's Version is empty")
	}
}

// The binary has the bridge's commands and no site's.
func TestRoot(t *testing.T) {
	var out bytes.Buffer
	if err := root(strings.NewReader(""), &out).Run(context.Background(), []string{"san_remote", "--help"}); err != nil {
		t.Fatal(err)
	}
	help := out.String()
	for _, c := range []string{"serve", "browsers", "tabs", "exec", "open", "navigate", "close", "focus", "screenshot", "mcp"} {
		if !strings.Contains(help, "   "+c) {
			t.Errorf("help has no %s:\n%s", c, help)
		}
	}
	for _, c := range []string{"threads", "api", "shopee"} {
		if strings.Contains(help, "   "+c+" ") {
			t.Errorf("help has the site command %s:\n%s", c, help)
		}
	}
}
