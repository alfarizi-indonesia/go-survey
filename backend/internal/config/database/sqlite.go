package config_database

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import path from survei-bi to go-survey
import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	config "go-survey/internal/config"

	_ "modernc.org/sqlite"
)

func InitSQLiteDB() (*sql.DB, error) {
	appDir := config.GetAppDirectory()

	configPath := filepath.Join(appDir, "config", "database", "sqlite.json")

	db, err := ConnectSQLiteDB(configPath)
	if err != nil {
		log.Fatalf("ERROR Unsuccessfully connected to SQLite database: %v\n", err)
	}
	fmt.Printf("INFO Successfully connected to SQLite database\n")

	return db, err
}

type ConfigDatabase struct {
	Database struct {
		Driver           string `json:"driver"`
		File             string `json:"file"`
		ConnectionString string `json:"connection_string"`
	} `json:"database"`
}

func ConnectSQLiteDB(configPath string) (*sql.DB, error) {
	dbDir := config.GetDbDirectory()

	fileData, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("ERROR Unsuccessfully read config file: %w\n", err)
	}

	var config ConfigDatabase
	err = json.Unmarshal(fileData, &config)
	if err != nil {
		return nil, fmt.Errorf("ERROR Unsuccessfully parsed (json) config file: %w\n", err)
	}

	file := config.Database.File
	filePath := filepath.Join(dbDir, file)

	connectionString := strings.ReplaceAll(config.Database.ConnectionString, "${path}", filePath)
	db, err := sql.Open(config.Database.Driver, connectionString)
	if err != nil {
		return nil, fmt.Errorf("ERROR Unsuccessfully opened database: %w\n", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ERROR Unsuccessfully pinged database: %w\n", err)
	}
	log.Printf("INFO Successfully initialized database\n")

	return db, nil
}
