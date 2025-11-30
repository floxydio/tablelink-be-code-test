package domain

import "time"

type TMItem struct {
	UUID      string
	Name      string
	Price     float32
	Status    int32
	CreatedAt *time.Time
	UpdatedAt *time.Time
	DeletedAt *time.Time
}
