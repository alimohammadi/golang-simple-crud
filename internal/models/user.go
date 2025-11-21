package models

import "time"




type User struct {
	ID            int64          `json:"id"`
	CreatedAt     time.Time      `json:"createdAt"`
	Username      string         `json:"username"`
	PhoneNumber   string         `json:"phoneNumber"`
	Email         string         `json:"email"`
	Password      string         `json:"password"`
	Version       int            `json:"version"`
	AssignedGames []AssignedGame `json:"assignedGames,omitempty"`
}
