package models

import "time"

type ErrorResponse struct {
	Error string `json:"error" example:"invalid credentials"`
}

type MessageResponse struct {
	Message string `json:"message" example:"pong"`
}

type UserSummary struct {
	ID    uint   `json:"id" example:"1"`
	Name  string `json:"name" example:"Ada Lovelace"`
	Email string `json:"email" example:"ada@example.com"`
}

type UserResponse struct {
	Data UserSummary `json:"data"`
}

type TokenDetails struct {
	Token     string    `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	ExpiresAt time.Time `json:"expires_at" example:"2026-05-18T04:30:00Z"`
}

type TokenResponse struct {
	Data TokenDetails `json:"data"`
}

type PaginationMeta struct {
	Page  int `json:"page" example:"1"`
	Limit int `json:"limit" example:"20"`
}

type TaskResponse struct {
	Data Task `json:"data"`
}

type TasksResponse struct {
	Data []Task         `json:"data"`
	Meta PaginationMeta `json:"meta"`
}
