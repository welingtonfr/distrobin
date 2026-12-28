package id

import "uuid"

func New() uuid.UUID {
	return uuid.NewV7()
}
