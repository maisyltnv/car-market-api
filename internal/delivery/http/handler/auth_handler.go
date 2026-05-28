package handler

import (
	"github.com/carmarket/api/internal/usecase"
	"github.com/carmarket/api/pkg/response"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles auth endpoints.
type AuthHandler struct {
	auth *usecase.AuthUseCase
}

// NewAuthHandler creates auth handler.
func NewAuthHandler(auth *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// SendOTP POST /auth/otp/send — simulates OTP delivery.
func (h *AuthHandler) SendOTP(c *gin.Context) {
	var body struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, "invalid request", err.Error())
		return
	}
	code, err := h.auth.SendOTP(body.Phone)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	// Dev only: return OTP in response. Remove in production.
	response.OK(c, gin.H{
		"message": "OTP sent successfully",
		"dev_otp": code,
	}, "OTP sent")
}

// Register POST /auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var in usecase.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "invalid request", err.Error())
		return
	}
	out, err := h.auth.Register(in)
	if err != nil {
		response.BadRequest(c, err.Error(), nil)
		return
	}
	response.Created(c, out, "registration successful")
}

// Login POST /auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var in usecase.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, "invalid request", err.Error())
		return
	}
	out, err := h.auth.Login(in)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}
	response.OK(c, out, "login successful")
}
