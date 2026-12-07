package monsters

import "context"

type Repository interface {
	GetByID(ctx context.Context, slug string) (*Monster, error)
}
