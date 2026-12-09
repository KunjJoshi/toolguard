package paths_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/KunjJoshi/toolguard/internal/paths"
)

func TestHomeDefaultsToDotToolguard(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv(paths.HomeEnv, "")

	got, err := paths.Home()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(userHome, ".toolguard"); got != want {
		t.Errorf("Home() = %s, want %s", got, want)
	}
}

func TestHomeHonorsEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv(paths.HomeEnv, home)

	got, err := paths.Home()
	if err != nil {
		t.Fatal(err)
	}
	if got != home {
		t.Errorf("Home() = %s, want %s", got, home)
	}
}

func TestHomeRejectsRelativeEnv(t *testing.T) {
	for _, rel := range []string{"toolguard", "./x", "../x"} {
		t.Setenv(paths.HomeEnv, rel)
		if _, err := paths.Home(); !errors.Is(err, paths.ErrRelativeHome) {
			t.Errorf("%s=%q: error = %v, want %v", paths.HomeEnv, rel, err, paths.ErrRelativeHome)
		}
	}
}

type layoutCase struct {
	name string
	get  func() (string, error)
	want string
}

// TestLayout passes the paths functions themselves as values; no
// anonymous functions are needed.
func TestLayout(t *testing.T) {
	home := t.TempDir()
	t.Setenv(paths.HomeEnv, home)

	cases := []layoutCase{
		{name: "config", get: paths.ConfigFile, want: filepath.Join(home, "config.json")},
		{name: "rules", get: paths.RulesDir, want: filepath.Join(home, "rules")},
		{name: "detections", get: paths.DetectionsDir, want: filepath.Join(home, "detections")},
	}
	for _, c := range cases {
		got, err := c.get()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s = %s, want %s", c.name, got, c.want)
		}
	}
}
