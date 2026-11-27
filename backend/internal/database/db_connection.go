package database

import (
	"encoding/json"
	"fmt"
	"os"

	models "github.com/EzequielN24/PartSync/backend/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Config struct {
	DSN string `json:"dsn"`
}

func DBConnection() (*gorm.DB, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		return nil, fmt.Errorf("error al leer config.json: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("error al parsear config.json: %w", err)
	}
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("error al conectar a MySQL: %w", err)
	}

	if err := db.AutoMigrate(&models.Repuesto{}); err != nil {
		return nil, fmt.Errorf("error en AutoMigrate: %w", err)
	}

	fmt.Println("Conectado a MySQL y tabla repuestos migrada.")
	return db, nil
}
