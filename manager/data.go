package manager

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"bitbucket.org/epicglue/api/model"
	"github.com/jinzhu/gorm"
	"github.com/pkg/errors"
	"github.com/yezooz/null"
)

type DefaultDataManager struct {
	DB *gorm.DB
}

func NewDefaultDataManager() DataManager {
	return &DefaultDataManager{
		DB: postgres.NewPostgres(),
	}
}

func (m DefaultDataManager) Channels(user *model.User) ([]model.Channel, error) {
	channels := []model.Channel{}

	var query string
	if user == nil {
		query = "user_id IS NULL AND is_active = TRUE AND is_hidden = FALSE"
	} else {
		query = "(user_id = ? OR user_id IS NULL) AND is_active = TRUE AND is_hidden = FALSE"
	}

	if db := m.DB.Where(query, user.Id).Find(&channels); db.Error != nil {
		return nil, db.Error
	}

	return channels, nil
}

func (m DefaultDataManager) Channel(user *model.User, channelId int64) (*model.Channel, error) {
	channel := model.Channel{}
	if db := m.DB.First(&channel, channelId); db.Error != nil {
		return nil, db.Error
	}
	return &channel, nil
}

func (m DefaultDataManager) CreateChannel(user *model.User, groupName string, name string, description *string) (*model.Channel, error) {
	channel := model.Channel{
		UserId:      null.IntFrom(user.Id),
		GroupName:   groupName,
		Name:        name,
		Description: null.StringFromPtr(description),
		IsActive:    true,
		IsHidden:    false,
	}

	if db := m.DB.Save(&channel); db.Error != nil {
		return nil, db.Error
	}

	return &channel, nil
}

func (m DefaultDataManager) UpdateChannel(user *model.User, channelId int64, groupName string, name string, description *string) (*model.Channel, error) {
	channel := model.Channel{}

	if db := m.DB.Find(&channel, channelId); db.Error != nil {
		return nil, errors.New("Failed to load channel")
	}

	if !channel.UserId.Valid || user.Id != channel.UserId.Int64 {
		return nil, errors.New("Channel doesn't belong to the user")
	}

	channel.GroupName = groupName
	channel.Name = name
	channel.Description = null.StringFromPtr(description)

	if db := m.DB.Save(&channel); db.Error != nil {
		return nil, db.Error
	}

	return &channel, nil
}

func (m DefaultDataManager) DeleteChannel(user *model.User, channelId int64) error {
	channel := model.Channel{}

	if db := m.DB.Find(&channel, channelId); db.Error != nil {
		return errors.New("Failed to load channel")
	}

	if !channel.UserId.Valid || user.Id != channel.UserId.Int64 {
		return errors.New("Channel doesn't belong to the user")
	}

	if db := m.DB.Delete(&channel); db.Error != nil {
		return db.Error
	}

	return nil
}

func (m DefaultDataManager) Pipes(user *model.User) ([]model.Pipe, error) {
	pipes := []model.Pipe{}

	if user == nil {
		return pipes, errors.New("User cannot be null")
	}

	if db := m.DB.Where("user_id = ? AND is_active = TRUE and is_hidden = FALSE", user.Id).Find(&pipes); db.Error != nil {
		return nil, db.Error
	}

	return pipes, nil
}

func (m DefaultDataManager) CreatePipe(user *model.User, groupName string, channelIds []int64) (model.Pipe, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) UpdatePipe(user *model.User, pipeId int64, groupName string, channelIds []int64) (model.Pipe, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) DeletePipe(user *model.User, pipeId int64) error {
	panic("Not implemented")
}
