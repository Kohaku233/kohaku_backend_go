package database

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kohaku233/kohaku_backend_go/internal/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	if err := ensureDatabaseDir(cfg.DatabasePath); err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect sqlite: %w", err)
	}

	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	if err := db.AutoMigrate(&model.Category{}, &model.Tag{}, &model.Post{}); err != nil {
		return nil, fmt.Errorf("auto migrate schema: %w", err)
	}

	return db, nil
}

func ensureDatabaseDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
