package manager

import "bitbucket.org/epicglue/api/model"

type DefaultDataManager struct {
}

func (m *DefaultDataManager) Channels(*model.User) ([]*model.Channel, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) CreateChannel(*model.User, *model.Channel) (*model.Channel, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) UpdateChannel(*model.User, *model.Channel) (*model.Channel, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) DeleteChannel(*model.User, *model.Channel) error {
	panic("Not implemented")
}

func (m *DefaultDataManager) Pipes(*model.User) ([]*model.Pipe, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) CreatePipe(*model.User, *model.Pipe) (*model.Pipe, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) UpdatePipe(*model.User, *model.Pipe) (*model.Pipe, error) {
	panic("Not implemented")
}

func (m *DefaultDataManager) DeletePipe(*model.User, *model.Pipe) error {
	panic("Not implemented")
}
