package worker_model

import "gitlab.com/epicglue/api/model"

type Processable interface {
	GetItem() *model.Item
	ProcessTask(*Task) error
}
