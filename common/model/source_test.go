package model_test

import "github.com/yezooz/api/common/model"

func GetTestSource() *model.Source {
	return &model.Source{
		Id:      5,
		Service: GetTestService(),
	}
}
