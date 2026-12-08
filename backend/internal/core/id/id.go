package id

import "uuid"

func New() uuid.UUID {
	return uuid.NewV7()
}

func Ensure(current *uuid.UUID) {
	if *current == uuid.Nil() {
		*current = New()
	}
}
