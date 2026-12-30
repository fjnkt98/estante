package ids

import "github.com/google/uuid"

type Source interface {
	New() uuid.UUID
}

type V7 struct{}

func (V7) New() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return id
}

type Fixed struct {
	ID uuid.UUID
}

func (f Fixed) New() uuid.UUID {
	return f.ID
}
