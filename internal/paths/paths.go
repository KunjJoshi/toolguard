// Package paths defines where ToolGuard keeps its files. Every other
// package asks here instead of building paths itself, so the layout is
// written down exactly once:
//
//	~/.toolguard/            Home()           ($TOOLGUARD_HOME overrides it)
//	├── config.json          ConfigFile()     settings (P1.3)
//	├── rules/               RulesDir()       user rule files (P1.2)
//	└── detections/          DetectionsDir()  one .jsonl file per session
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// HomeEnv overrides ToolGuard's home folder.
	HomeEnv = "TOOLGUARD_HOME"

	homeDirName       = ".toolguard"
	configFileName    = "config.json"
	rulesDirName      = "rules"
	detectionsDirName = "detections"
)

// ErrRelativeHome is returned when TOOLGUARD_HOME is not an absolute path.
// Hooks run in whatever folder Claude Code is working in, so a relative
// home would put ToolGuard's files in a different place for each project.
var ErrRelativeHome = errors.New(HomeEnv + " must be an absolute path")

// Home returns $TOOLGUARD_HOME if set, otherwise ~/.toolguard.
func Home() (string, error) {
	if home := os.Getenv(HomeEnv); home != "" {
		if !filepath.IsAbs(home) {
			return "", fmt.Errorf("%w, got %q", ErrRelativeHome, home)
		}
		return filepath.Clean(home), nil
	}
	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}
	return filepath.Join(userHome, homeDirName), nil
}

// ConfigFile returns the settings file path.
func ConfigFile() (string, error) {
	return underHome(configFileName)
}

// RulesDir returns the folder for user rule files.
func RulesDir() (string, error) {
	return underHome(rulesDirName)
}

// DetectionsDir returns the folder for detection records.
func DetectionsDir() (string, error) {
	return underHome(detectionsDirName)
}

func underHome(name string) (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, name), nil
}
