package manager

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"bitbucket.org/epicglue/api/model"
	"github.com/jinzhu/gorm"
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

	db := m.DB.Where("(user_id = ? OR user_id IS NULL) AND is_active = TRUE AND is_hidden = FALSE", user.Id).Find(&channels)

	if db.Error != nil {
		return nil, db.Error
	}

	return channels, nil
}

func (m DefaultDataManager) CreateChannel(user *model.User, channel *model.Channel) (model.Channel, error) {
	if user != nil {
		channel.UserId = null.IntFrom(user.Id)
	}
	channel.IsActive = true
	channel.IsHidden = false

	db := m.DB.Save(channel)

	if db.Error != nil {
		return *channel, db.Error
	}

	return *channel, nil
}

func (m DefaultDataManager) UpdateChannel(*model.User, *model.Channel) (model.Channel, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) DeleteChannel(*model.User, *model.Channel) error {
	panic("Not implemented")
}

func (m DefaultDataManager) Pipes(*model.User) ([]model.Pipe, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) CreatePipe(*model.User, *model.Pipe) (model.Pipe, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) UpdatePipe(*model.User, *model.Pipe) (model.Pipe, error) {
	panic("Not implemented")
}

func (m DefaultDataManager) DeletePipe(*model.User, *model.Pipe) error {
	panic("Not implemented")
}
