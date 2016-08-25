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
	Id        int64            `json:"id"`
	UserId    int64            `json:"-"`
	Channels  pq.Int64Array    `json:"channels"`
	Query     pg_helpers.JSONB `json:"query"`
	GroupName string           `json:"group_name"`
	IsActive  bool             `json:"-"`
	IsHidden  bool             `json:"-"`
	CreatedAt time.Time        `json:"-"`
	UpdatedAt null.Time        `json:"-"`
}

func (p Pipe) TableName() string {
	return "pipe"
}
