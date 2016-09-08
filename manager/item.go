package manager

import "bitbucket.org/epicglue/api/model"

type ItemId string

type Item interface {
	Add(*model.Item) (*model.Item, error)
	Update(ItemId, *model.Item) (*model.Item, error)
	Delete(ItemId) error
}
