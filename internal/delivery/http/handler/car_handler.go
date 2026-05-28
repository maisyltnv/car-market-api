package handler

import (
	"mime/multipart"
	"strconv"

	"github.com/carmarket/api/internal/repository"
	"github.com/carmarket/api/internal/usecase"
	"github.com/carmarket/api/pkg/jwt"
	"github.com/carmarket/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CarHandler handles car endpoints.
type CarHandler struct {
	cars *usecase.CarUseCase
}

// NewCarHandler creates car handler.
func NewCarHandler(cars *usecase.CarUseCase) *CarHandler {
	return &CarHandler{cars: cars}
}

// List GET /cars — smart filter + pagination
func (h *CarHandler) List(c *gin.Context) {
	f := parseCarFilter(c)
	cars, total, err := h.cars.ListCars(f)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	totalPages := int(total) / f.PerPage
	if int(total)%f.PerPage > 0 {
		totalPages++
	}
	response.OKWithMeta(c, cars, response.Meta{
		Page: f.Page, PerPage: f.PerPage, Total: total, TotalPages: totalPages,
	}, "cars retrieved")
}

// GetByID GET /cars/:id
func (h *CarHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid car id", nil)
		return
	}
	car, err := h.cars.GetCarByID(id)
	if err != nil {
		response.NotFound(c, "car not found")
		return
	}
	response.OK(c, car, "car retrieved")
}

// Create POST /cars — multipart with images
func (h *CarHandler) Create(c *gin.Context) {
	claims := c.MustGet("auth_claims").(*jwt.Claims)

	var in usecase.CreateCarInput
	if err := c.ShouldBind(&in); err != nil {
		response.BadRequest(c, "invalid car data", err.Error())
		return
	}
	form, _ := c.MultipartForm()
	var files []*multipart.FileHeader
	if form != nil && form.File["images"] != nil {
		files = form.File["images"]
	}

	car, err := h.cars.CreateCar(claims.UserID, in, files)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, car, "listing created — pending verification")
}

func parseCarFilter(c *gin.Context) repository.CarFilter {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "12"))
	f := repository.CarFilter{
		Brand:          c.Query("brand"),
		Gearbox:        c.Query("gearbox"),
		Fuel:           c.Query("fuel"),
		VerifiedStatus: c.Query("verified_status"),
		Search:         c.Query("search"),
		Page:           page,
		PerPage:        perPage,
	}
	if v := c.Query("min_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MinPrice = &p
		}
	}
	if v := c.Query("max_price"); v != "" {
		if p, err := strconv.ParseFloat(v, 64); err == nil {
			f.MaxPrice = &p
		}
	}
	if v := c.Query("min_year"); v != "" {
		if y, err := strconv.Atoi(v); err == nil {
			f.MinYear = &y
		}
	}
	if v := c.Query("max_year"); v != "" {
		if y, err := strconv.Atoi(v); err == nil {
			f.MaxYear = &y
		}
	}
	if v := c.Query("max_mileage"); v != "" {
		if m, err := strconv.Atoi(v); err == nil {
			f.MaxMileage = &m
		}
	}
	return f
}
