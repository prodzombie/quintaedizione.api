package magicitems

import "context"

type Repository interface {
	GetByID(ctx context.Context, slug string) (*MagicItem, error)
}
