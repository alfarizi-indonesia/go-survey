package config_database

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create SQLite OLAP database initializer connecting to database/survey-olap.db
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

	config "go-survey-analytic/internal/config"

	_ "modernc.org/sqlite"
)

func InitSQLiteDB() (*sql.DB, error) {
	appDir := config.GetAppDirectory()

	configPath := filepath.Join(appDir, "config", "database", "sqlite.json")

	db, err := ConnectSQLiteDB(configPath)
	if err != nil {
		log.Fatalf("ERROR Unsuccessfully connected to SQLite OLAP database: %v\n", err)
	}
	fmt.Printf("INFO Successfully connected to SQLite OLAP database\n")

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

	var cfg ConfigDatabase
	err = json.Unmarshal(fileData, &cfg)
	if err != nil {
		return nil, fmt.Errorf("ERROR Unsuccessfully parsed (json) config file: %w\n", err)
	}

	file := cfg.Database.File
	filePath := filepath.Join(dbDir, file)

	connectionString := strings.ReplaceAll(cfg.Database.ConnectionString, "${path}", filePath)
	db, err := sql.Open(cfg.Database.Driver, connectionString)
	if err != nil {
		return nil, fmt.Errorf("ERROR Unsuccessfully opened OLAP database: %w\n", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ERROR Unsuccessfully pinged OLAP database: %w\n", err)
	}
	log.Printf("INFO Successfully initialized OLAP database\n")

	return db, nil
}
