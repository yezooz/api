package test_helper

import (
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/null"
)

func MakeTestUser() model.User {
	freshUser := model.User{
		Email:    helpers.RandomEmail(),
		Password: null.StringFrom(helpers.RandomString(64)),
	}

	return freshUser
}
