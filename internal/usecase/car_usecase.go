package usecase

import (
	"errors"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/carmarket/api/internal/domain"
	"github.com/carmarket/api/internal/repository"
	"github.com/google/uuid"
)

// CarUseCase handles car listing business logic.
type CarUseCase struct {
	cars       *repository.CarRepository
	uploadDir  string
	maxUpload  int64
}

// NewCarUseCase creates car use case.
func NewCarUseCase(cars *repository.CarRepository, uploadDir string, maxMB int64) *CarUseCase {
	return &CarUseCase{cars: cars, uploadDir: uploadDir, maxUpload: maxMB * 1024 * 1024}
}

// CreateCarInput for new listing.
type CreateCarInput struct {
	Brand       string  `json:"brand" binding:"required"`
	Model       string  `json:"model" binding:"required"`
	Year        int     `json:"year" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Mileage     int     `json:"mileage"`
	Gearbox     string  `json:"gearbox" binding:"required"`
	Fuel        string  `json:"fuel" binding:"required"`
	Color       string  `json:"color"`
	Description string  `json:"description"`
	Location    string  `json:"location"`
	View360URL  string  `json:"view_360_url"`
}

// ListCars returns filtered paginated cars.
func (uc *CarUseCase) ListCars(f repository.CarFilter) ([]domain.Car, int64, error) {
	return uc.cars.List(f, true)
}

// GetCarByID returns single car.
func (uc *CarUseCase) GetCarByID(id uuid.UUID) (*domain.Car, error) {
	return uc.cars.FindByID(id)
}

// CreateCar creates listing for seller with uploaded media files.
func (uc *CarUseCase) CreateCar(sellerID uuid.UUID, in CreateCarInput, files []*multipart.FileHeader) (*domain.Car, error) {
	car := &domain.Car{
		SellerID:       sellerID,
		Brand:          in.Brand,
		Model:          in.Model,
		Year:           in.Year,
		Price:          in.Price,
		Mileage:        in.Mileage,
		Gearbox:        in.Gearbox,
		Fuel:           in.Fuel,
		Color:          in.Color,
		Description:    in.Description,
		Location:       in.Location,
		View360URL:     in.View360URL,
		VerifiedStatus: domain.StatusPending,
		IsPublished:    false,
	}

	var media []domain.CarMedia
	if err := os.MkdirAll(uc.uploadDir, 0755); err != nil {
		return nil, err
	}
	for i, fh := range files {
		if fh.Size > uc.maxUpload {
			return nil, errors.New("file too large")
		}
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
		if !allowed[ext] {
			continue
		}
		name := uuid.New().String() + ext
		dest := filepath.Join(uc.uploadDir, name)
		if err := saveUploadedFile(fh, dest); err != nil {
			return nil, err
		}
		media = append(media, domain.CarMedia{
			URL:       "/uploads/" + name,
			MediaType: "image",
			SortOrder: i,
			IsCover:   i == 0,
		})
	}

	if err := uc.cars.Create(car, media); err != nil {
		return nil, err
	}
	return uc.cars.FindByID(car.ID)
}

func saveUploadedFile(fh *multipart.FileHeader, dest string) error {
	src, err := fh.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = out.ReadFrom(src)
	return err
}
