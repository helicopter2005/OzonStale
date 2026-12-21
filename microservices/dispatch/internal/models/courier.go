package models

import "github.com/google/uuid"

type Courier struct {
	ID     uuid.UUID
	Name   string
	Status string
}
