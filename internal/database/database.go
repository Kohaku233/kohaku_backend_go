package database

import (
	"log"

	"github.com/Kohaku233/kohaku_backend_go/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	cfg := config.AppConfig.Database
	var dialector gorm.Dialector

	switch cfg.Driver {
	case "sqlite":
		dialector = sqlite.Open(cfg.DSN)
	default:
		log.Fatalf("Unsupported database driver: %s", cfg.Driver)
	}

	var gormLogLevel logger.LogLevel
	if config.AppConfig.Server.Mode == "debug" {
		gormLogLevel = logger.Info
	} else {
		gormLogLevel = logger.Warn
	}

	var err error
	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := DB.AutoMigrate(
		&model.User{},
		&model.Post{},
		&model.Category{},
		&model.Tag{},
	); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	log.Println("Database initialized successfully")
}
