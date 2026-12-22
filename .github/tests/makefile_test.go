package makefiletest

import (
	"context"
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMakeTargetsCheckRootModule(t *testing.T) {
	makePath, err := exec.LookPath("make")
	if err != nil {
		t.Skipf("Makefile fixtures require make: %v", err)
	}
	makefile, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		childOnly  bool
		target     string
		source     string
		testSource string
		wantError  string
	}{
		{name: "build valid root", target: "build", source: "package fixture\n"},
		{name: "reject root compile error", target: "build",
			source:    "package fixture\nvar _ = rootBuildFailure\n",
			wantError: "undefined: rootBuildFailure"},
		{name: "test child without root packages", target: "tests", childOnly: true},
		{name: "test valid root", target: "tests", source: "package fixture\n",
			testSource: "package fixture\nimport \"testing\"\nfunc TestRoot(t *testing.T) {}\n"},
		{name: "reject race-only root test failure", target: "tests", source: "//go:build race\n\npackage fixture\n",
			testSource: "//go:build race\n\npackage fixture\nimport \"testing\"\nfunc TestRoot(t *testing.T) { t.Fatal(\"race-only-failure\") }\n",
			wantError:  "race-only-failure"},
		{name: "reject root test failure", target: "tests", source: "package fixture\n",
			testSource: "package fixture\nimport \"testing\"\nfunc TestRoot(t *testing.T) { t.Fatal(\"root-test-failure\") }\n",
			wantError:  "root-test-failure"},
	}
	for _, tt := range tests {
		tt := tt // The template supports Go 1.21 loop semantics.
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Darwin supports the race detector without cgo.
			if tt.target == "tests" && runtime.GOOS != "darwin" && !build.Default.CgoEnabled {
				t.Skip("make tests requires cgo for the race detector on this platform")
			}
			dir := t.TempDir()
			files := map[string][]byte{
				"Makefile": makefile,
				"go.mod":   []byte("module example.com/fixture\n\ngo 1.21\n"),
			}
			components := ""
			if tt.childOnly {
				components = "child"
				if err := os.Mkdir(filepath.Join(dir, components), 0700); err != nil {
					t.Fatal(err)
				}
				files["child/Makefile"] = []byte("tests:\n\t@echo child-ran\n")
			} else {
				files["root.go"] = []byte(tt.source)
			}
			if tt.testSource != "" {
				files["root_test.go"] = []byte(tt.testSource)
			}
			for name, contents := range files {
				if err := os.WriteFile(filepath.Join(dir, name), contents, 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, makePath, tt.target, "COMPONENTS="+components)
			// Bound output draining when a child retains the pipes after make exits.
			cmd.WaitDelay = 5 * time.Second
			cmd.Dir = dir
			// Parent test-selection flags must not suppress the fixture tests.
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=")
			output, err := cmd.CombinedOutput()
			if ctx.Err() != nil {
				t.Fatalf("make %s timed out: %s", tt.target, output)
			}
			if tt.wantError == "" {
				if err != nil {
					t.Fatalf("make %s rejected valid root: %v\n%s", tt.target, err, output)
				}
				if tt.childOnly && !strings.Contains(string(output), "child-ran") {
					t.Fatalf("child tests did not run: %s", output)
				}
				return
			}
			if err == nil || !strings.Contains(string(output), tt.wantError) {
				t.Fatalf("make %s = %v, want failure containing %q\n%s", tt.target, err, tt.wantError, output)
			}
		})
	}
}
