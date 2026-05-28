package repository

import (
	"github.com/carmarket/api/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// InspectionRepository handles inspection reports.
type InspectionRepository struct {
	db *gorm.DB
}

// NewInspectionRepository creates inspection repository.
func NewInspectionRepository(db *gorm.DB) *InspectionRepository {
	return &InspectionRepository{db: db}
}

// Create saves inspection and marks car verified.
func (r *InspectionRepository) Create(report *domain.InspectionReport) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(report).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Car{}).Where("id = ?", report.CarID).Updates(map[string]interface{}{
			"verified_status": domain.StatusVerified,
			"inspector_id":    report.InspectorID,
			"is_published":    true,
		}).Error
	})
}

// FindByCarID returns inspection for a car.
func (r *InspectionRepository) FindByCarID(carID uuid.UUID) (*domain.InspectionReport, error) {
	var report domain.InspectionReport
	err := r.db.Preload("Inspector").Where("car_id = ?", carID).First(&report).Error
	if err != nil {
		return nil, err
	}
	return &report, nil
}
