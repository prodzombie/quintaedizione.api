package classes

import (
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

func ErrClassNotFound(id string) *shared.AppError {
	return shared.NewNotFoundError("Class", id)
}

func ErrSubclassNotFound(id string) *shared.AppError {
	return shared.NewNotFoundError("Subclass", id)
}
