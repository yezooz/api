package manager

import "bitbucket.org/epicglue/api/model"

type Media interface {
	Create(*model.Item, *model.Media)
	Delete(*model.Item, *model.Media)
}
