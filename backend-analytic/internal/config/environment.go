package config

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create environment directory helpers resolving backend-analytic app root and shared database folder
import (
	"os"
	"path/filepath"
)

func GetAppDirectory() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}

		dir = parent
	}
}

func GetDbDirectory() string {
	appDir := GetAppDirectory()

	return filepath.Join(filepath.Dir(appDir), "database")
}
