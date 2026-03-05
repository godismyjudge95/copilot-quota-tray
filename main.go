package main

import (
	"log"
	"os"
	"path/filepath"

	"copilot-quota-tray/internal/tray"
)

func main() {
	// Set up logging
	logDir, err := os.UserConfigDir()
	if err == nil {
		logPath := filepath.Join(logDir, "copilot-quota-tray", "app.log")
		os.MkdirAll(filepath.Dir(logPath), 0700)
		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			defer logFile.Close()
			log.SetOutput(logFile)
		}
	}

	log.Println("Starting Copilot Quota Tray application")

	app := tray.New()
	app.Run()
}
