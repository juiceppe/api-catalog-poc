package catalog

import (
	"context"
	"errors"
)

// Store is the transport-agnostic catalogue operations interface. Both the
// HTTP backend and the goose CLI consume it; tests may swap a JSONStore for
// an in-memory fake.
type Store interface {
	List(ctx context.Context) ([]API, error)
	Get(ctx context.Context, id string) (*API, error)
	Create(ctx context.Context, api API) error
	Update(ctx context.Context, api API) error
	Delete(ctx context.Context, id string) error
}

// ErrNotFound is returned when an ID does not exist in the store.
var ErrNotFound = errors.New("api not found")

// ErrDuplicate is returned by Create when the ID already exists. The
// frontend's DuplicateAPIError surfaces the same condition.
var ErrDuplicate = errors.New("api with this name+owner+environment already exists")
