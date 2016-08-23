package model

import "github.com/yezooz/null"

type UserItem struct {
	Id        int64     `json:"id"`
	Item      *Item     `json:"item"`
	User      *User     `json:"user"`
	Channels  []int64   `json:"channels"`
	IsRead    bool      `json:"read"`
	IsGlued   bool      `json:"glued"`
	IsIndexed bool      `json:"-"`
	IsDeleted bool      `json:"glued"`
	CreatedAt null.Time `json:"-"`
	UpdatedAt null.Time `json:"-"`
}

func (u UserItem) TableName() string {
	return "user_item"
}
