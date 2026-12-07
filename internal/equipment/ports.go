package equipment

import "context"

type Repository interface {
	GetByID(ctx context.Context, slug string) (*Equipment, error)
}
