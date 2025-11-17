package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

type User struct {
	ID           int            `json:"id"`
	Email        string         `json:"email"`
	PhoneNumber  string         `json:"phone_number"`
	FullName     string         `json:"full_name"`
	AvatarURL    sql.NullString `json:"avatar_url"`
	Permissions  int64          `json:"permissions"`
	IsSuperAdmin bool           `json:"is_super_admin"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	Password    string `json:"password" binding:"required,min=8"`
	FullName    string `json:"full_name" binding:"required"`
}

type LoginRequest struct {
	EmailOrPhone string `json:"email_or_phone" binding:"required"`
	Password     string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name"`
}

type LoginResponse struct {
	Token        string `json:"token"`
	UserID       int    `json:"user_id"`
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	AvatarURL    string `json:"avatar_url"`
	Permissions  int64  `json:"permissions"`
	IsSuperAdmin bool   `json:"is_super_admin"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// UserPermissionInfo thông tin phân quyền user
type UserPermissionInfo struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	FullName     string `json:"full_name"`
	Permissions  int64  `json:"permissions"`
	IsSuperAdmin bool   `json:"is_super_admin"`
}

// SetPermissionRequest request set quyền
// Lưu ý: Permissions có thể = 0 (không có quyền nào), nên KHÔNG dùng binding:"required"
type SetPermissionRequest struct {
	TargetUserID int64 `json:"target_user_id" binding:"required"`
	Permissions  int64 `json:"permissions"`
}

// AddPermissionRequest request thêm quyền
type AddPermissionRequest struct {
	TargetUserID int64 `json:"target_user_id" binding:"required"`
	Permission   int64 `json:"permission" binding:"required"`
}

// RemovePermissionRequest request loại bỏ quyền
type RemovePermissionRequest struct {
	TargetUserID int64 `json:"target_user_id" binding:"required"`
	Permission   int64 `json:"permission" binding:"required"`
}

// MarshalJSON custom JSON marshaling để handle sql.NullString
func (u User) MarshalJSON() ([]byte, error) {
	type UserAlias User
	avatarURL := ""
	if u.AvatarURL.Valid {
		avatarURL = u.AvatarURL.String
	}
	
	return json.Marshal(&struct {
		*UserAlias
		AvatarURL string `json:"avatar_url"`
	}{
		UserAlias: (*UserAlias)(&u),
		AvatarURL: avatarURL,
	})
}
