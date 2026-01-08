package models

import "github.com/gofrs/uuid/v5"

type URL struct {
	ID       uuid.UUID
	Original string
	Shorten  string
}
