package main

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create backend-analytic API entrypoint initializing logger, survey-olap.db, and unified OLAP HTTP server
import (
	"fmt"
	"go-survey-analytic/internal/config"
	configDB "go-survey-analytic/internal/config/database"
	"io"
	"log"
	"os"
	"path/filepath"
)

func setupLogger() (*os.File, error) {
	appDir := config.GetAppDirectory()
	logDir := filepath.Join(appDir, "log")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log dir: %w", err)
	}
	logPath := filepath.Join(logDir, "app.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	multiWriter := io.MultiWriter(os.Stderr, logFile)
	log.SetOutput(multiWriter)
	return logFile, nil
}

func main() {
	logFile, err := setupLogger()
	if err != nil {
		log.Fatalf("ERROR Unsuccessfully initialized logger: %v\n", err)
	}
	fmt.Printf("INFO Successfully initialized logger\n")
	defer logFile.Close()

	db, err := configDB.InitSQLiteDB()
	if err != nil {
		log.Fatalf("ERROR Unsuccessfully initialized OLAP database: %v\n", err)
	}
	fmt.Printf("INFO Successfully initialized OLAP database\n")
	defer db.Close()

	if err := config.InitServer(db); err != nil {
		log.Fatalf("ERROR Unsuccessfully started analytics server: %v\n", err)
	}
}
