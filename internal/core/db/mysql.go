package db

import (
	"fmt"
	"time"

	"tenderin-api/internal/core/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBCharset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 🔥 IMPORTANT — Connection Pool (WAJIB di production)
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(25)                 // max koneksi aktif
	sqlDB.SetMaxIdleConns(10)                 // koneksi idle
	sqlDB.SetConnMaxLifetime(5 * time.Minute) // refresh koneksi

	return db, nil
}
