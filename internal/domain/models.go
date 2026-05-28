package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User roles
const (
	RoleBuyer    = "buyer"
	RoleSeller   = "seller"
	RoleInspector = "inspector"
	RoleAdmin    = "admin"
)

// Verified statuses
const (
	StatusPending   = "pending"
	StatusInReview  = "in_review"
	StatusVerified  = "verified"
	StatusRejected  = "rejected"
)

// User represents platform users.
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Phone        string    `gorm:"uniqueIndex;size:20;not null" json:"phone"`
	Email        string    `gorm:"size:255" json:"email,omitempty"`
	FullName     string    `gorm:"not null" json:"full_name"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"type:varchar(20);not null;default:buyer" json:"role"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// FinancingPartner for loan integration.
type FinancingPartner struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name             string    `gorm:"not null" json:"name"`
	LogoURL          string    `json:"logo_url,omitempty"`
	BaseInterestRate float64   `gorm:"type:decimal(5,2);not null" json:"base_interest_rate"`
	MaxTermMonths    int       `gorm:"not null" json:"max_term_months"`
	MinDownPaymentPct float64  `gorm:"type:decimal(5,2);not null" json:"min_down_payment_pct"`
	ContactPhone     string    `json:"contact_phone,omitempty"`
	IsActive         bool      `gorm:"default:true" json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
}

// Car listing entity.
type Car struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SellerID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"seller_id"`
	Seller         *User          `gorm:"foreignKey:SellerID" json:"seller,omitempty"`
	Brand          string         `gorm:"index;size:100;not null" json:"brand"`
	Model          string         `gorm:"size:100;not null" json:"model"`
	Year           int            `gorm:"index;not null" json:"year"`
	Price          float64        `gorm:"type:decimal(12,2);index;not null" json:"price"`
	Mileage        int            `gorm:"not null;default:0" json:"mileage"`
	Gearbox        string         `gorm:"type:varchar(20);not null" json:"gearbox"`
	Fuel           string         `gorm:"type:varchar(20);not null" json:"fuel"`
	Color          string         `gorm:"size:50" json:"color,omitempty"`
	Description    string         `gorm:"type:text" json:"description,omitempty"`
	Location       string         `gorm:"size:255" json:"location,omitempty"`
	VerifiedStatus string         `gorm:"type:varchar(20);index;default:pending" json:"verified_status"`
	InspectorID    *uuid.UUID     `gorm:"type:uuid" json:"inspector_id,omitempty"`
	IsPublished    bool           `gorm:"default:false;index" json:"is_published"`
	View360URL     string         `json:"view_360_url,omitempty"`
	Media          []CarMedia     `gorm:"foreignKey:CarID" json:"media,omitempty"`
	Inspection     *InspectionReport `gorm:"foreignKey:CarID" json:"inspection,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

// CarMedia for gallery / 360 assets.
type CarMedia struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CarID     uuid.UUID `gorm:"type:uuid;not null;index" json:"car_id"`
	URL       string    `gorm:"not null" json:"url"`
	MediaType string    `gorm:"size:20;default:image" json:"media_type"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IsCover   bool      `gorm:"default:false" json:"is_cover"`
	CreatedAt time.Time `json:"created_at"`
}

// InspectionReport expert verification.
type InspectionReport struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CarID         uuid.UUID      `gorm:"type:uuid;uniqueIndex;not null" json:"car_id"`
	InspectorID   uuid.UUID      `gorm:"type:uuid;not null" json:"inspector_id"`
	Inspector     *User          `gorm:"foreignKey:InspectorID" json:"inspector,omitempty"`
	EngineScore   int            `gorm:"not null" json:"engine_score"`
	BodyScore     int            `gorm:"not null" json:"body_score"`
	InteriorScore int            `gorm:"not null" json:"interior_score"`
	OverallScore  int            `gorm:"not null" json:"overall_score"`
	Summary       string         `gorm:"type:text" json:"summary,omitempty"`
	DocumentURLs  []string `gorm:"serializer:json" json:"document_urls,omitempty"`
	InspectedAt   time.Time      `json:"inspected_at"`
	CreatedAt     time.Time      `json:"created_at"`
}

// LoanInquiry tracks finance applications.
type LoanInquiry struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	CarID          *uuid.UUID `gorm:"type:uuid" json:"car_id,omitempty"`
	PartnerID      *uuid.UUID `gorm:"type:uuid" json:"partner_id,omitempty"`
	VehiclePrice   float64    `json:"vehicle_price"`
	DownPayment    float64    `json:"down_payment"`
	InterestRate   float64    `json:"interest_rate"`
	TermMonths     int        `json:"term_months"`
	MonthlyPayment float64    `json:"monthly_payment"`
	Status         string     `gorm:"default:pending" json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
}

// OTPStore simulates OTP verification (in-memory would be Redis in prod).
type OTPStore struct {
	Phone   string
	Code    string
	Expires time.Time
}

// BeforeCreate hooks
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (c *Car) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
