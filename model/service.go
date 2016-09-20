package model

import (
	"gitlab.com/epicglue/api/connection/database/postgres"
	"database/sql"
	"github.com/Sirupsen/logrus"
	"github.com/yezooz/null"
	"runtime/debug"
)

type Service struct {
	ID          int64     `json:"id,omitempty"`
	CategoryID  int64     `json:"-"`
	ShortName   string    `json:"short_name"`
	Name        string    `json:"name,omitempty"`
	Description string    `json:"description,omitempty"`
	IsVisible   bool      `json:"-"`
	CreatedAt   null.Time `json:"-"`
	UpdatedAt   null.Time `json:"-"`
}