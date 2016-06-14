// +build integration

package user_store_elasticsearch_test

import (
	"github.com/stretchr/testify/assert"
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/common/model"
	"github.com/yezooz/api/common/test_helper"
	"github.com/yezooz/api/user/store/index/elasticsearch"
	"github.com/yezooz/null"
	"testing"
)

func TestNewUser(t *testing.T) {
	userStore := user_store_elasticsearch.NewUserStoreElasticsearch()

	newUser := &model.User{
		Id:       helpers.RandomNumber(8),
		Email:    helpers.RandomEmail(),
		Password: null.StringFrom(helpers.RandomString(8)),
		PlanName: model.PLAN_FREE,
	}

	assert.Nil(t, userStore.CreateIndexForUser(newUser))

	assert.True(t, test_helper.HasIndex(newUser.IndexName()))
}
