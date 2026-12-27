package database

import (
	"fmt"
	"log"

	"job-portal-backend/config"
	"job-portal-backend/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	var logLevel logger.LogLevel
	if cfg.AppEnv == "production" {
		logLevel = logger.Error
	} else {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.CandidateProfile{},
		&domain.Company{},
		&domain.Job{},
		&domain.Application{},
		&domain.Resume{},
		&domain.Skill{},
		&domain.CandidateSkill{},
		&domain.JobSkill{},
		&domain.SavedJob{},
		&domain.Education{},
		&domain.Experience{},
		&domain.Interview{},
		&domain.Notification{},
		&domain.CompanyReview{},
		&domain.JobAlert{},
		&domain.Report{},
	)
}