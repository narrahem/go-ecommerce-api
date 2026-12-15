package domain

import (
	"time"
)

type User struct {
	ID           uint64    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	PasswordHash string    `json:"-"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserDevice struct {
	ID           uint64     `json:"id"`
	UserID       uint64     `json:"user_id"`
	DeviceID     string     `json:"device_id"`
	DeviceName   *string    `json:"device_name,omitempty"`
	DeviceType   string     `json:"device_type"`
	OS           *string    `json:"os,omitempty"`
	OSVersion    *string    `json:"os_version,omitempty"`
	AppVersion   *string    `json:"app_version,omitempty"`
	IPAddress    *string    `json:"ip_address,omitempty"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type RefreshToken struct {
	ID        uint64     `json:"id"`
	UserID    uint64     `json:"user_id"`
	DeviceID  uint64     `json:"device_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
