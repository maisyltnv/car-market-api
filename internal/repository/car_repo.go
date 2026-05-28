package repository

import (
	"strings"

	"github.com/carmarket/api/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CarFilter holds smart search / filter criteria.
type CarFilter struct {
	Brand          string
	MinPrice       *float64
	MaxPrice       *float64
	MinYear        *int
	MaxYear        *int
	MaxMileage     *int
	Gearbox        string
	Fuel           string
	VerifiedStatus string
	Search         string
	Page           int
	PerPage        int
}

// CarRepository handles car persistence.
type CarRepository struct {
	db *gorm.DB
}

// NewCarRepository creates a car repository.
func NewCarRepository(db *gorm.DB) *CarRepository {
	return &CarRepository{db: db}
}

// Create saves a car with optional media.
func (r *CarRepository) Create(car *domain.Car, media []domain.CarMedia) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(car).Error; err != nil {
			return err
		}
		for i := range media {
			media[i].CarID = car.ID
		}
		if len(media) > 0 {
			return tx.Create(&media).Error
		}
		return nil
	})
}

// FindByID loads car with media and inspection.
func (r *CarRepository) FindByID(id uuid.UUID) (*domain.Car, error) {
	var car domain.Car
	err := r.db.Preload("Media").Preload("Inspection").Preload("Inspection.Inspector").
		Preload("Seller").First(&car, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &car, nil
}

// List returns paginated filtered cars (published only for public).
func (r *CarRepository) List(f CarFilter, publishedOnly bool) ([]domain.Car, int64, error) {
	q := r.db.Model(&domain.Car{})
	if publishedOnly {
		q = q.Where("is_published = ?", true)
	}

	if f.Brand != "" {
		q = q.Where("LOWER(brand) = ?", strings.ToLower(f.Brand))
	}
	if f.MinPrice != nil {
		q = q.Where("price >= ?", *f.MinPrice)
	}
	if f.MaxPrice != nil {
		q = q.Where("price <= ?", *f.MaxPrice)
	}
	if f.MinYear != nil {
		q = q.Where("year >= ?", *f.MinYear)
	}
	if f.MaxYear != nil {
		q = q.Where("year <= ?", *f.MaxYear)
	}
	if f.MaxMileage != nil {
		q = q.Where("mileage <= ?", *f.MaxMileage)
	}
	if f.Gearbox != "" {
		q = q.Where("gearbox = ?", f.Gearbox)
	}
	if f.Fuel != "" {
		q = q.Where("fuel = ?", f.Fuel)
	}
	if f.VerifiedStatus != "" {
		q = q.Where("verified_status = ?", f.VerifiedStatus)
	}
	if f.Search != "" {
		s := "%" + strings.ToLower(f.Search) + "%"
		q = q.Where("LOWER(brand) LIKE ? OR LOWER(model) LIKE ? OR LOWER(description) LIKE ?", s, s, s)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := f.Page
	if page < 1 {
		page = 1
	}
	perPage := f.PerPage
	if perPage < 1 || perPage > 50 {
		perPage = 12
	}
	offset := (page - 1) * perPage

	var cars []domain.Car
	err := q.Preload("Media").Order("created_at DESC").
		Offset(offset).Limit(perPage).Find(&cars).Error
	return cars, total, err
}

// UpdateStatus updates verification workflow status.
func (r *CarRepository) UpdateStatus(id uuid.UUID, status string, inspectorID *uuid.UUID) error {
	updates := map[string]interface{}{"verified_status": status}
	if inspectorID != nil {
		updates["inspector_id"] = inspectorID
	}
	return r.db.Model(&domain.Car{}).Where("id = ?", id).Updates(updates).Error
}

// Publish sets car as published.
func (r *CarRepository) Publish(id uuid.UUID) error {
	return r.db.Model(&domain.Car{}).Where("id = ?", id).Update("is_published", true).Error
}
