package repository

import (
	"log"

	"github.com/carmarket/api/internal/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB opens PostgreSQL connection and runs migrations.
func NewDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&domain.User{},
		&domain.FinancingPartner{},
		&domain.Car{},
		&domain.CarMedia{},
		&domain.InspectionReport{},
		&domain.LoanInquiry{},
	); err != nil {
		return nil, err
	}

	seedPartners(db)
	log.Println("database connected and migrated")
	return db, nil
}

func seedPartners(db *gorm.DB) {
	var count int64
	db.Model(&domain.FinancingPartner{}).Count(&count)
	if count > 0 {
		return
	}
	partners := []domain.FinancingPartner{
		{Name: "Lao Auto Finance", BaseInterestRate: 8.5, MaxTermMonths: 84, MinDownPaymentPct: 10},
		{Name: "Trust Motors Credit", BaseInterestRate: 9.2, MaxTermMonths: 72, MinDownPaymentPct: 15},
	}
	db.Create(&partners)
}
