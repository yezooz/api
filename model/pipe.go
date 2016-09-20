package model

import (
	"bitbucket.org/epicglue/api/helpers/pg_helpers"
	"github.com/lib/pq"
	"github.com/yezooz/null"
	"time"
)

// Pipe is a connection between one or channel.
//
// Once pipe is established, items are starting to flow in
// and are later indexed
type Pipe struct {
	ID        int64            `json:"id"`
	UserID    int64            `json:"-"`
	Channels  []int64    `json:"channels"`
	Query     interface{} `json:"query"`
	GroupName string           `json:"group_name"`
	IsActive  bool             `json:"-"`
	IsHidden  bool             `json:"-"`
	CreatedAt time.Time        `json:"-"`
	UpdatedAt null.Time        `json:"-"`
}
