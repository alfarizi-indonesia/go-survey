package config

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import path from survei-bi to go-survey
import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"go-survey/internal/server"
)

func InitServer(db *sql.DB) error {
	appDir := GetAppDirectory()
	configPath := filepath.Join(appDir, "config", "server.json")

	/// Updated By : alfarizi.indonesia@gmail.com
	/// Updated Date : 09.12.2026
	/// Updated Desc : Return error cleanly from InitServer without falsely printing success on bind failure
	return StartServer(configPath, db)
}

type ConfigServer struct {
	Development struct {
		Port string `json:"port"`
	} `json:"Development"`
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

	/// Updated By : alfarizi.indonesia@gmail.com
	/// Updated Date : 09.12.2026
	/// Updated Desc : Use unified AppServer to expose all /api/v1 resource endpoints and log listening port
	fmt.Printf("INFO Starting unified API server on :%s\n", config.Development.Port)
	svr := server.NewAppServer(config.Development.Port, db)
	err = svr.Start()
	if err != nil {
		return fmt.Errorf("ERROR Unsuccessfully started server: %w", err)
	}

	return nil
}
