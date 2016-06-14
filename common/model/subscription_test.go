package model_test

import "bitbucket.org/epicglue/common/model"

func GetTestSubscription() *model.Subscription {
	return &model.Subscription{
		Id:     10,
		Source: GetTestSource(),
	}
}
