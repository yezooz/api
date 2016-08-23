package model

import "github.com/yezooz/null"

type ItemRaw struct {
	Hash      string    `json:"hash"`
	JSON      []byte    `json:"json"`
	Text      []byte    `json:"text"`
	CreatedAt null.Time `json:"-"`
	UpdatedAt null.Time `json:"-"`
}

func (i ItemRaw) TableName() string {
	return "item_raw"
}
