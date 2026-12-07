package pkg

import "errors"

var (
	ErrNotImplementedYet error = errors.New("not implemented yet")
	ErrNotFound          error = errors.New("not found")
)

