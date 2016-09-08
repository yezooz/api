package manager

import "bitbucket.org/epicglue/api/model"

type PipeId int64

type Pipe interface {
	ById(ChannelId) (*model.Pipe, error)
	All() ([]model.Pipe, error)

	Create(groupName string, channelIds []ChannelId) (*model.Pipe, error)
	Update(pipeId PipeId, groupName string, channelIds []ChannelId) (*model.Pipe, error)
	Delete(PipeId) error
}
