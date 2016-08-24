package model

import (
	"github.com/yezooz/null"
	"time"
)

// Pipe is a connection between one or channel.
//
// Once pipe is established, items are starting to flow in
// and are later indexed
type Pipe struct {
	Id        int64     `json:"id"`
	User      *User     `json:"user"`
	Channels  []int64   `json:"channels"`
	Query     string    `json:"query"`
	Tag       string    `json:"tag"`
	IsActive  bool      `json:"is_active"`
	IsDeleted bool      `json:"is_deleted"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt null.Time `json:"-"`
}

func (p Pipe) TableName() string {
	return "pipe"
}
