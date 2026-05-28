package usecase

import (
	"errors"

	"github.com/carmarket/api/internal/domain"
	"github.com/carmarket/api/internal/repository"
	"github.com/google/uuid"
)

// InspectionUseCase handles expert verification.
type InspectionUseCase struct {
	inspections *repository.InspectionRepository
	cars        *repository.CarRepository
}

// NewInspectionUseCase creates inspection use case.
func NewInspectionUseCase(
	inspections *repository.InspectionRepository,
	cars *repository.CarRepository,
) *InspectionUseCase {
	return &InspectionUseCase{inspections: inspections, cars: cars}
}

// CreateInspectionInput expert form data.
type CreateInspectionInput struct {
	EngineScore   int      `json:"engine_score" binding:"required,min=0,max=100"`
	BodyScore     int      `json:"body_score" binding:"required,min=0,max=100"`
	InteriorScore int      `json:"interior_score" binding:"required,min=0,max=100"`
	Summary       string   `json:"summary"`
	DocumentURLs  []string `json:"document_urls"`
}

// GetByCarID returns inspection report for a car.
func (uc *InspectionUseCase) GetByCarID(carID uuid.UUID) (*domain.InspectionReport, error) {
	return uc.inspections.FindByCarID(carID)
}

// Create submits expert inspection and grants verified status.
func (uc *InspectionUseCase) Create(
	carID, inspectorID uuid.UUID,
	in CreateInspectionInput,
) (*domain.InspectionReport, error) {
	car, err := uc.cars.FindByID(carID)
	if err != nil {
		return nil, errors.New("car not found")
	}
	if car.VerifiedStatus == domain.StatusVerified {
		return nil, errors.New("car already verified")
	}

	overall := (in.EngineScore + in.BodyScore + in.InteriorScore) / 3
	report := &domain.InspectionReport{
		CarID:         carID,
		InspectorID:   inspectorID,
		EngineScore:   in.EngineScore,
		BodyScore:     in.BodyScore,
		InteriorScore: in.InteriorScore,
		OverallScore:  overall,
		Summary:       in.Summary,
		DocumentURLs:  in.DocumentURLs,
	}
	if err := uc.inspections.Create(report); err != nil {
		return nil, err
	}
	return uc.inspections.FindByCarID(carID)
}
