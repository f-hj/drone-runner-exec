// Copyright 2019 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package daemon

import (
	"runtime"
	"strings"
	"testing"
)

// This test verifies that on macOS the minimal PATH that launchd
// hands the service is extended with the directories used by
// homebrew, and that an explicit DRONE_RUNNER_PATH still wins.
func TestFromEnviron_DarwinPath(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("darwin only")
	}
	t.Setenv("DRONE_RPC_HOST", "localhost")
	t.Setenv("DRONE_RPC_SECRET", "secret")
	t.Setenv("PATH", "/usr/bin:/bin")

	config, err := FromEnviron()
	if err != nil {
		t.Fatal(err)
	}
	got := config.Runner.Environ["PATH"]
	want := "/usr/bin:/bin:/opt/homebrew/bin:/opt/homebrew/sbin:/usr/local/bin:/usr/local/sbin"
	if got != want {
		t.Errorf("Got PATH %q, want %q", got, want)
	}

	// an explicitly configured path is used verbatim.
	t.Setenv("DRONE_RUNNER_PATH", "/custom/bin")
	config, err = FromEnviron()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := config.Runner.Environ["PATH"], "/custom/bin"; got != want {
		t.Errorf("Got PATH %q, want %q", got, want)
	}
	if strings.Contains(config.Runner.Environ["PATH"], "homebrew") {
		t.Errorf("Expect configured path to override the darwin default")
	}
}

func TestAppendPath(t *testing.T) {
	tests := []struct {
		path string
		dirs []string
		want string
	}{
		// appends the missing directories, preserving order.
		{
			path: "/usr/bin:/bin",
			dirs: []string{"/opt/homebrew/bin", "/usr/local/bin"},
			want: "/usr/bin:/bin:/opt/homebrew/bin:/usr/local/bin",
		},
		// does not duplicate a directory already on the path.
		{
			path: "/opt/homebrew/bin:/usr/bin",
			dirs: []string{"/opt/homebrew/bin", "/usr/local/bin"},
			want: "/opt/homebrew/bin:/usr/bin:/usr/local/bin",
		},
		// does not duplicate a repeated directory argument.
		{
			path: "/usr/bin",
			dirs: []string{"/usr/local/bin", "/usr/local/bin"},
			want: "/usr/bin:/usr/local/bin",
		},
		// handles an empty path.
		{
			path: "",
			dirs: []string{"/opt/homebrew/bin"},
			want: "/opt/homebrew/bin",
		},
	}
	for _, test := range tests {
		if got, want := appendPath(test.path, test.dirs...), test.want; got != want {
			t.Errorf("appendPath(%q, %q) = %q, want %q",
				test.path, test.dirs, got, want)
		}
	}
}
