package model_test

import "bitbucket.org/epicglue/common/model"

func GetTestSource() *model.Source {
	return &model.Source{
		Id:      5,
		Service: GetTestService(),
	}
}
