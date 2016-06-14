package worker_model

import "bitbucket.org/epicglue/common/model"

type Processable interface {
	GetItem() *model.Item
	ProcessTask(*Task) error
}
