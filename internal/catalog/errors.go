package catalog

import "errors"

var (
	ErrNotFound = errors.New("catalog item not found")
	ErrConflict = errors.New("catalog item already exists")
)

type ValidationError struct {
	Message string
}

func (err ValidationError) Error() string {
	return err.Message
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

func IsConflict(err error) bool {
	return errors.Is(err, ErrConflict)
}
