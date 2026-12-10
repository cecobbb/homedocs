package repo

import (
	"database/sql"
	"errors"

	"github.com/oklog/ulid/v2"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrAlreadySetup = errors.New("household account already initialized")
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func newID() string {
	return ulid.Make().String()
}
