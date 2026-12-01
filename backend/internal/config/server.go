package config

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"survei-bi/internal/server"
)

func InitServer(db *sql.DB) error {
	appDir := GetAppDirectory()
	configPath := filepath.Join(appDir, "config", "server.json")

	err := StartServer(configPath, db)

	fmt.Printf("Successfully start server\n")

	return err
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

	svr := server.NewAuthServer(config.Development.Port, db)
	err = svr.Start()
	if err != nil {
		return fmt.Errorf("ERROR Unsuccessfully started server: %w", err)
	}

	return nil
}
