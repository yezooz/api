package worker_model

import "github.com/yezooz/api/common/model"

type Processable interface {
	GetItem() *model.Item
	ProcessTask(*Task) error
}
