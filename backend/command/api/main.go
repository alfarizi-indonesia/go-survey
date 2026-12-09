package main

/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 08.12.2026
/// Updated Desc : Update internal package import paths from survei-bi to go-survey
import (
	"fmt"
	"go-survey/internal/config"
	configDB "go-survey/internal/config/database"
	"io"
	"log"
	"os"
	"path/filepath"
)

func setupLogger() (*os.File, error) {
	appDir := config.GetAppDirectory()
	// Adjust according to where your app runs:
	// If GetAppDirectory() returns the project root, use filepath.Join(appDir, "backend", "log")
	// If it returns backend directly, use filepath.Join(appDir, "log")
	logDir := filepath.Join(appDir, "log")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log dir: %w", err)
	}
	logPath := filepath.Join(logDir, "app.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	// io.MultiWriter writes to BOTH terminal (stderr) and the log file.
	// (If you only want file logging, just pass logFile into log.SetOutput)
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
		log.Fatalf("ERROR Unsuccessfully initialized database: %v\n", err)
	}
	fmt.Printf("INFO Successfully initialized database\n")
	defer db.Close()

	/// Updated By : alfarizi.indonesia@gmail.com
	/// Updated Date : 09.12.2026
	/// Updated Desc : Handle error returned by config.InitServer instead of ignoring startup failures
	if err := config.InitServer(db); err != nil {
		log.Fatalf("ERROR Unsuccessfully started server: %v\n", err)
	}
}
