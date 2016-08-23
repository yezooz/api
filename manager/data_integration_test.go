package manager_test

import (
	"bitbucket.org/epicglue/api/model"
	"github.com/yezooz/null"
	"testing"
	"time"
)

// CHECK
// data
// built objects

func TestDefaultDataManager_Channels(t *testing.T) {
	setup()

	// Insert some test data
	now := time.Now()

	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), Tag: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300, CreatedAt: now}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), Tag: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300, CreatedAt: now}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), Tag: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300, CreatedAt: now}
	DB.Save(&ch1).Save(&ch2).Save(&ch3)

	// TODO: Ask DataManager for channels

	// TODO: Check how many public and private channels are returned for u1 and u2

	// TODO: Check models

}
