package database

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3" // Driver de SQLite
)

type DBManager struct {
	Conn *sql.DB
}

// InitDB inicializa el archivo de base de datos y crea las tablas
func InitDB(filepath string) (*DBManager, error) {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		return nil, err
	}

	// Crear tablas si no existen
	queries := []string{
		`CREATE TABLE IF NOT EXISTS ia_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			video_id TEXT,
			file_name TEXT,
			labels TEXT,
			confidence REAL,
			processed_at DATETIME
		);`,
		`CREATE TABLE IF NOT EXISTS iot_alerts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			device_id TEXT,
			device_type TEXT,
			cpu_load REAL,
			buffer_time REAL,
			timestamp DATETIME
		);`,
	}

	for _, query := range queries {
		_, err = db.Exec(query)
		if err != nil {
			return nil, err
		}
	}

	fmt.Println("[💾 DB] Base de datos SQLite inicializada y tablas creadas.")
	return &DBManager{Conn: db}, nil
}

// SaveIAResult guarda el análisis de un video
func (mgr *DBManager) SaveIAResult(videoID, fileName, labels string, confidence float64) error {
	query := `INSERT INTO ia_results (video_id, file_name, labels, confidence, processed_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`
	_, err := mgr.Conn.Exec(query, videoID, fileName, labels, confidence)
	return err
}

// SaveIoTAlert guarda una alerta de dispositivo crítico
func (mgr *DBManager) SaveIoTAlert(deviceID, deviceType string, cpu, buffer float64) error {
	query := `INSERT INTO iot_alerts (device_id, device_type, cpu_load, buffer_time, timestamp) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`
	_, err := mgr.Conn.Exec(query, deviceID, deviceType, cpu, buffer)
	return err
}
