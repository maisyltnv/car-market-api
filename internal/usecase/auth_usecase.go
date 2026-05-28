package usecase

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/carmarket/api/internal/domain"
	"github.com/carmarket/api/internal/repository"
	"github.com/carmarket/api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthUseCase handles registration, login, and OTP simulation.
type AuthUseCase struct {
	users    *repository.UserRepository
	jwt      *jwt.Manager
	otpStore map[string]domain.OTPStore
	otpMu    sync.RWMutex
}

// NewAuthUseCase creates auth use case.
func NewAuthUseCase(users *repository.UserRepository, jwtMgr *jwt.Manager) *AuthUseCase {
	return &AuthUseCase{
		users:    users,
		jwt:      jwtMgr,
		otpStore: make(map[string]domain.OTPStore),
	}
}

// RegisterInput for new user signup.
type RegisterInput struct {
	Phone    string `json:"phone" binding:"required"`
	Email    string `json:"email"`
	FullName string `json:"full_name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role"`
	OTPCode  string `json:"otp_code" binding:"required"`
}

// LoginInput for authentication.
type LoginInput struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password"`
	OTPCode  string `json:"otp_code"`
}

// AuthOutput returned after successful auth.
type AuthOutput struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse safe user DTO.
type UserResponse struct {
	ID       string `json:"id"`
	Phone    string `json:"phone"`
	Email    string `json:"email,omitempty"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

// SendOTP simulates sending OTP (returns code in dev for testing).
func (uc *AuthUseCase) SendOTP(phone string) (string, error) {
	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	uc.otpMu.Lock()
	uc.otpStore[phone] = domain.OTPStore{
		Phone:   phone,
		Code:    code,
		Expires: time.Now().Add(5 * time.Minute),
	}
	uc.otpMu.Unlock()
	// In production: send via SMS gateway
	return code, nil
}

func (uc *AuthUseCase) verifyOTP(phone, code string) error {
	uc.otpMu.RLock()
	otp, ok := uc.otpStore[phone]
	uc.otpMu.RUnlock()
	if !ok || otp.Code != code || time.Now().After(otp.Expires) {
		return errors.New("invalid or expired OTP")
	}
	return nil
}

// Register creates a new user after OTP verification.
func (uc *AuthUseCase) Register(in RegisterInput) (*AuthOutput, error) {
	if err := uc.verifyOTP(in.Phone, in.OTPCode); err != nil {
		return nil, err
	}
	_, err := uc.users.FindByPhone(in.Phone)
	if err == nil {
		return nil, errors.New("phone already registered")
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	role := in.Role
	if role == "" {
		role = domain.RoleBuyer
	}
	user := &domain.User{
		Phone:        in.Phone,
		Email:        in.Email,
		FullName:     in.FullName,
		PasswordHash: string(hash),
		Role:         role,
	}
	if err := uc.users.Create(user); err != nil {
		return nil, err
	}
	return uc.buildAuthOutput(user)
}

// Login authenticates via password or OTP.
func (uc *AuthUseCase) Login(in LoginInput) (*AuthOutput, error) {
	user, err := uc.users.FindByPhone(in.Phone)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	if in.OTPCode != "" {
		if err := uc.verifyOTP(in.Phone, in.OTPCode); err != nil {
			return nil, err
		}
	} else if in.Password != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
			return nil, errors.New("invalid credentials")
		}
	} else {
		return nil, errors.New("password or otp_code required")
	}
	return uc.buildAuthOutput(user)
}

func (uc *AuthUseCase) buildAuthOutput(user *domain.User) (*AuthOutput, error) {
	token, err := uc.jwt.GenerateToken(user.ID, user.Phone, user.Role)
	if err != nil {
		return nil, err
	}
	return &AuthOutput{
		Token: token,
		User: UserResponse{
			ID:       user.ID.String(),
			Phone:    user.Phone,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	}, nil
}
