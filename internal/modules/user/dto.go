package user

import "time"

type CreateRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=150"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	IsActive *bool  `json:"is_active"`
}

type UpdateRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=150"`
	Email    string `json:"email" binding:"required,email,max=150"`
	IsActive *bool  `json:"is_active"`
}

type Response struct {
	ID              uint64     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	IsActive        bool       `json:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func mapResponse(u User) Response {
	return Response{
		ID:              u.ID,
		Name:            u.Name,
		Email:           u.Email,
		IsActive:        u.IsActive,
		EmailVerifiedAt: u.EmailVerifiedAt,
		LastLoginAt:     u.LastLoginAt,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}
