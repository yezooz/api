package manager_test

import (
	"bitbucket.org/epicglue/api/manager"
	"bitbucket.org/epicglue/api/model"
	"github.com/stretchr/testify/assert"
	"github.com/yezooz/null"
	"testing"
)

// CHECK
// data
// built objects

// TODO: make tests parallelable
//       create ad-hoc databases?
func TestDefaultDataManager_Channels(t *testing.T) {
	setup()
	defer tearDown()

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	u2 := model.User{Username: "test_user_2"}
	DB.Save(&u1).Save(&u2)

	ch1 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub images"), GroupName: "reddit", Name: "/r/images", IsActive: true, MinRefresh: 300}
	ch2 := model.Channel{Cmd: null.StringFrom("reddit --first 10 --sub wtf"), GroupName: "reddit", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch3 := model.Channel{UserId: null.IntFrom(u1.Id), GroupName: "own", Name: "/r/wtf", IsActive: true, MinRefresh: 300}
	ch4 := model.Channel{GroupName: "hidden", Name: "hidden channel", IsActive: true, IsHidden: true, MinRefresh: 300}
	ch5 := model.Channel{UserId: null.IntFrom(u2.Id), GroupName: "not_active", Name: "not active channel", IsActive: false, MinRefresh: 300}
	DB.Save(&ch1).Save(&ch2).Save(&ch3).Save(&ch4).Save(&ch5)

	// Test
	var (
		dm manager.DataManager = &manager.DefaultDataManager{
			DB: DB,
		}
		channels []model.Channel
		err      error
	)

	channels, err = dm.Channels(&u1)
	assert.Nil(t, err)
	assert.Len(t, channels, 3)
	//ChannelsAreEqual(t, ch1, channels[0])
	//ChannelsAreEqual(t, ch2, channels[1])
	//ChannelsAreEqual(t, ch3, channels[2])

	channels, err = dm.Channels(&u2)
	assert.Nil(t, err)
	assert.Len(t, channels, 2)
	//ChannelsAreEqual(t, ch1, channels[0])
	//ChannelsAreEqual(t, ch2, channels[1])
}

func TestDefaultDataManager_CreateChannel(t *testing.T) {
	setup()
	defer tearDown()

	// Insert some test data
	u1 := model.User{Username: "test_user"}
	DB.Save(&u1)

	// Test
	var (
		dm manager.DataManager = &manager.DefaultDataManager{
			DB: DB,
		}
		channel  model.Channel
		channels []model.Channel
		err      error
	)

	channel, err = dm.CreateChannel(&u1, "group", "name", nil)
	channels, err = dm.Channels(&u1)

	assert.Nil(t, err)
	assert.Len(t, channels, 1)
	assert.True(t, channel.UserId.Valid)
	assert.Equal(t, channel.UserId.Int64, u1.Id)
	assert.False(t, channel.ServiceProfileId.Valid)
	assert.Equal(t, "group", channel.GroupName)
	assert.Equal(t, "name", channel.Name)
	assert.False(t, channel.Description.Valid)
	assert.True(t, channel.IsActive)
	assert.False(t, channel.IsHidden)

	desc := "description"
	channel, err = dm.CreateChannel(&u1, "group", "name2", &desc)
	channels, err = dm.Channels(&u1)

	assert.Nil(t, err)
	assert.Len(t, channels, 2)
	assert.True(t, channel.Description.Valid)
	assert.Equal(t, "description", channel.Description.String)
}

//func TestDefaultDataManager_UpdateChannel(t *testing.T) {
//    setup()
//    defer tearDown()
//
//    // Insert some test data
//    u1 := model.User{Username: "test_user"}
//    u2 := model.User{Username: "test_user_2"}
//    DB.Save(&u1).Save(&u2)
//
//    service := model.Service{}
//    DB.First(&service)
//
//    sp1 := model.ServiceProfile{UserId: u1.Id, ServiceId: service.Id, Identifier: helpers.RandomString(8), FriendlyName: "John Smith"}
//
//    ch1 := model.Channel{GroupName: "u1", Name: "own"}
//    ch2 := model.Channel{GroupName: "u1", Name: "own", Description: null.StringFrom("description"), ServiceProfileId: null.IntFrom(sp1.Id)}
//
//    var (
//        dm manager.DataManager = &manager.DefaultDataManager{
//            DB: DB,
//        }
//        channel  model.Channel
//        channels []model.Channel
//        err      error
//    )
//
//    // Validate test data
//    channel, err = dm.CreateChannel(&u1, &ch1)
//    assert.Nil(t, err)
//    assert.NotNil(t, channel)
//
//    channel, err = dm.CreateChannel(&u2, &ch2)
//    assert.Nil(t, err)
//    assert.NotNil(t, channel)
//
//    channels, err = dm.Channels(&u1)
//    assert.Len(t, channels, 1)
//    channels, err = dm.Channels(&u2)
//    assert.Len(t, channels, 1)
//
//    // Test
//    upCh := &channels[0]
//    upCh.Name = "new name"
//    upCh.Description = null.StringFrom("new description")
//    channel, err = dm.UpdateChannel(&u1, &channels[0])
//}

func TestDefaultDataManager_DeleteChannel(t *testing.T) {

}

// Helpers
//
//func ChannelsAreEqual(t *testing.T, a model.Channel, b model.Channel) {
//	// Round times since Postgres rounds to nearest millisecond
//	// also convert to UTC to avoid timezone confusion
//	a.CreatedAt = a.CreatedAt.Round(time.Millisecond).UTC()
//	b.CreatedAt = b.CreatedAt.Round(time.Millisecond).UTC()
//	if a.UpdatedAt.Valid {
//		a.UpdatedAt.Time = a.UpdatedAt.Time.Round(time.Millisecond).UTC()
//		b.UpdatedAt.Time = b.UpdatedAt.Time.Round(time.Millisecond).UTC()
//	}
//
//	assert.EqualValues(t, a, b)
//}
//
//func PipesAreEqual(t *testing.T, a model.Pipe, b model.Pipe) {
//	// Round times since Postgres rounds to nearest millisecond
//	// also convert to UTC to avoid timezone confusion
//	a.CreatedAt = a.CreatedAt.Round(time.Millisecond).UTC()
//	b.CreatedAt = b.CreatedAt.Round(time.Millisecond).UTC()
//	if a.UpdatedAt.Valid {
//		a.UpdatedAt.Time = a.UpdatedAt.Time.Round(time.Millisecond).UTC()
//		b.UpdatedAt.Time = b.UpdatedAt.Time.Round(time.Millisecond).UTC()
//	}
//
//	assert.EqualValues(t, a, b)
//}
