package config

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create analytics server configuration loader starting unified OLAP AppServer
import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"go-survey-analytic/internal/server"
)

func InitServer(db *sql.DB) error {
	appDir := GetAppDirectory()
	configPath := filepath.Join(appDir, "config", "server.json")

	return StartServer(configPath, db)
}

type ConfigServer struct {
	Development struct {
		Port string `json:"port"`
	} `json:"development"`
}

func StartServer(configPath string, db *sql.DB) error {
	fileData, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("ERROR Unsuccessfully read config file: %w\n", err)
	}

	var config ConfigServer
	err = json.Unmarshal(fileData, &config)
	if err != nil {
		return fmt.Errorf("ERROR Unsuccessfully parsed (json) config file: %w\n", err)
	}

	fmt.Printf("INFO Starting unified analytics API server on :%s\n", config.Development.Port)
	svr := server.NewAppServer(config.Development.Port, db)
	err = svr.Start()
	if err != nil {
		return fmt.Errorf("ERROR Unsuccessfully started analytics server: %w", err)
	}

	return nil
}
