package storage

import "errors"

var (
	ErrURLExists     = errors.New("url already exists")
	ErrURLNotFound   = errors.New("no rows")
	ErrURLNotDeleted = errors.New("no rows deleted")
)
