package manager

import (
	"bitbucket.org/epicglue/api/item/data_source"
	"bitbucket.org/epicglue/api/model"
)

type Search interface {
	Search(*data_source.DataSource) ([]*model.Item, error)
}
