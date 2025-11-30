package domain

import "time"

type TMIngredient struct {
	UUID        string
	Name        string
	CauseAlergy bool
	Type        int32
	Status      int32
	CreatedAt   time.Time
	UpdatedAt   *time.Time
	DeletedAt   *time.Time
}
