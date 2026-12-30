package ids

import "github.com/google/uuid"

type Source interface {
	New() uuid.UUID
}

type V7 struct{}

func (V7) New() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}

type Fixed struct {
	ID uuid.UUID
}

func (f Fixed) New() uuid.UUID {
	return f.ID
}
