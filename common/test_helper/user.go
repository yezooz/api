package test_helper

import (
	"bitbucket.org/epicglue/common/helpers"
	"bitbucket.org/epicglue/common/model"
	"github.com/yezooz/null"
)

func MakeTestUser() model.User {
	freshUser := model.User{
		Email:    helpers.RandomEmail(),
		Password: null.StringFrom(helpers.RandomString(64)),
	}

	return freshUser
}
