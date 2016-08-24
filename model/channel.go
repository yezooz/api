package model

import (
	"github.com/yezooz/null"
	"time"
)

// Channel is a item storage. Items can be added automatically but running defined CLIs
// but could also be populated by customer or 3rd party via the API
//
// If Cmd is null, channel is not populated automatically
// If User is null, channel is public
//
// ServiceProfile is optional for auto-populated channels, where client's token is needed
type Channel struct {
	Id               int64       `json:"id"`
	UserId           null.Int    `json:"-"`
	ServiceProfileId null.Int    `json:"-"`
	Cmd              null.String `json:"-"`
	GroupName        string      `json:"group_name"`
	Name             string      `json:"name"`
	Description      null.String `json:"description,omitempty"`
	IsActive         bool        `json:"-"`
	IsHidden         bool        `json:"-"`
	MinRefresh       int         `json:"-"`
	CreatedAt        time.Time   `json:"-"`
	UpdatedAt        null.Time   `json:"-"`
}

func (c Channel) TableName() string {
	return "channel"
}

//func (c Channel) User() *User {
//    if !c.UserId.Valid {
//        return nil
//    }
//
//    user := User{}
//    if db := postgres.NewPostgres().First(&user, c.UserId.Int64); db.Error != nil {
//        log.Error(c.UserId.Int64)
//        log.Error(db.Error)
//        return nil
//    }
//    return &user
//}
//
//func (c Channel) ServiceProfile() *ServiceProfile  {
//    if !c.ServiceProfileId.Valid {
//        return nil
//    }
//
//    sp := ServiceProfile{}
//    postgres.NewPostgres().First(&sp, c.ServiceProfileId.Int64)
//    return &sp
//}
