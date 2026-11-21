package dto

import "time"

type UserResponse struct {
	ID        uint      `json:"id" example:"1"`
	Email     string    `json:"email" example:"jane.doe@example.com"`
	FirstName string    `json:"firstName" example:"Jane"`
	LastName  string    `json:"lastName" example:"Doe"`
	Role      string    `json:"role" example:"customer"`
	CreatedAt time.Time `json:"createdAt" example:"2026-11-08T12:00:00Z"`
	UpdatedAt time.Time `json:"updatedAt" example:"2026-11-08T12:00:00Z"`
} // @name UserResponse

type UserListResponse struct {
	Items  []UserResponse `json:"items"`
	Total  int64          `json:"total" example:"42"`
	Limit  int            `json:"limit" example:"20"`
	Offset int            `json:"offset" example:"0"`
} // @name UserListResponse

type LoginResponse struct {
	AccessToken string       `json:"accessToken" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType   string       `json:"tokenType" example:"Bearer"`
	ExpiresAt   time.Time    `json:"expiresAt" example:"2026-11-09T12:00:00Z"`
	User        UserResponse `json:"user"`
} // @name LoginResponse
