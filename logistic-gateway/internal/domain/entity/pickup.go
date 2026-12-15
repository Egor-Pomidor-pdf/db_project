package entity

import "github.com/google/uuid"

type PickupPoint struct {
	ID      uuid.UUID `json:"id"`
	City    string    `json:"city"`
	Address string    `json:"address"`
	Hours   string    `json:"work_hours"`
	Active  bool      `json:"is_active"`
}
