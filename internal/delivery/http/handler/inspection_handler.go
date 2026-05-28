package handler

import (
	"github.com/carmarket/api/internal/usecase"
	"github.com/carmarket/api/pkg/jwt"
	"github.com/carmarket/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// InspectionHandler handles inspection endpoints.
type InspectionHandler struct {
	inspections *usecase.InspectionUseCase
}

// NewInspectionHandler creates inspection handler.
func NewInspectionHandler(inspections *usecase.InspectionUseCase) *InspectionHandler {
	return &InspectionHandler{inspections: inspections}
}

// GetByCarID GET /cars/:id/inspection
func (h *InspectionHandler) GetByCarID(c *gin.Context) {
	carID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid car id", nil)
		return
	}
	report, err := h.inspections.GetByCarID(carID)
	if err != nil {
		response.NotFound(c, "inspection report not found")
		return
	}
	response.OK(c, report, "inspection report retrieved")
}

// Create POST /cars/:id/inspection — expert only
func (h *InspectionHandler) Create(c *gin.Context) {
	claims := c.MustGet("auth_claims").(*jwt.Claims)
	carID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid car id", nil)
		return
	}
	var in usecase.CreateInspectionInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "invalid inspection data", err.Error())
		return
	}
	report, err := h.inspections.Create(carID, claims.UserID, in)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, report, "inspection submitted — car verified")
}
