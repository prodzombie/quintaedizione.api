package spells

import "context"

type Repository interface {
	GetByID(ctx context.Context, slug string) (*Spell, error)
}
