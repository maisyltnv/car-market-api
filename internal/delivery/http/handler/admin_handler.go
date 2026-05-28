package handler

import (
	"github.com/carmarket/api/internal/domain"
	"github.com/carmarket/api/internal/repository"
	"github.com/carmarket/api/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AdminHandler handles admin/inspector operations.
type AdminHandler struct {
	db   *gorm.DB
	cars *repository.CarRepository
}

// NewAdminHandler creates admin handler.
func NewAdminHandler(db *gorm.DB, cars *repository.CarRepository) *AdminHandler {
	return &AdminHandler{db: db, cars: cars}
}

// DashboardMetrics GET /admin/dashboard
func (h *AdminHandler) DashboardMetrics(c *gin.Context) {
	var active, verified, pending, loans int64
	h.db.Model(&domain.Car{}).Where("is_published = ?", true).Count(&active)
	h.db.Model(&domain.Car{}).Where("verified_status = ?", domain.StatusVerified).Count(&verified)
	h.db.Model(&domain.Car{}).Where("verified_status IN ?", []string{domain.StatusPending, domain.StatusInReview}).Count(&pending)
	h.db.Model(&domain.LoanInquiry{}).Where("status = ?", "pending").Count(&loans)

	response.OK(c, gin.H{
		"active_listings":  active,
		"verified_cars":    verified,
		"pending_approvals": pending,
		"loan_inquiries":   loans,
	}, "dashboard metrics")
}

// PendingQueue GET /admin/cars/pending
func (h *AdminHandler) PendingQueue(c *gin.Context) {
	cars, total, err := h.cars.List(repository.CarFilter{Page: 1, PerPage: 50}, false)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	var pending []domain.Car
	for _, car := range cars {
		if car.VerifiedStatus == domain.StatusPending || car.VerifiedStatus == domain.StatusInReview {
			pending = append(pending, car)
		}
	}
	response.OKWithMeta(c, pending, response.Meta{Page: 1, PerPage: 50, Total: total}, "pending queue")
}

// ApproveCar PATCH /admin/cars/:id/approve
func (h *AdminHandler) ApproveCar(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.cars.UpdateStatus(id, domain.StatusInReview, nil); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	_ = h.cars.Publish(id)
	response.OK(c, nil, "car approved for review")
}

// RejectCar PATCH /admin/cars/:id/reject
func (h *AdminHandler) RejectCar(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.cars.UpdateStatus(id, domain.StatusRejected, nil); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, nil, "car rejected")
}

// AssignInspector PATCH /admin/cars/:id/assign
func (h *AdminHandler) AssignInspector(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var body struct {
		InspectorID string `json:"inspector_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, "invalid request", nil)
		return
	}
	inspectorID, _ := uuid.Parse(body.InspectorID)
	if err := h.cars.UpdateStatus(id, domain.StatusInReview, &inspectorID); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.OK(c, nil, "inspector assigned")
}
