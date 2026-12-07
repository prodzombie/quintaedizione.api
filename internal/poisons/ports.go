package poisons

import "context"

type Repository interface {
	GetByID(ctx context.Context, slug string) (*Poison, error)
}
