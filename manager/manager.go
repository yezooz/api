package manager

import (
	"bitbucket.org/epicglue/api/item/data_source"
	"bitbucket.org/epicglue/api/model"
	"github.com/dogenzaka/go-iap/appstore"
)

type DataManager interface {
	Channels(*model.User) ([]model.Channel, error)
	Channel(user *model.User, channelId int64) (*model.Channel, error)
	CreateChannel(user *model.User, groupName string, name string, description *string) (*model.Channel, error)
	UpdateChannel(user *model.User, channelId int64, groupName string, name string, description *string) (*model.Channel, error)
	DeleteChannel(user *model.User, channelId int64) error

	Pipes(*model.User) ([]model.Pipe, error)
	Pipe(user *model.User, pipeId int64) (*model.Pipe, error)
	CreatePipe(user *model.User, groupName string, channelIds []int64) (*model.Pipe, error)
	UpdatePipe(user *model.User, pipeId int64, groupName string, channelIds []int64) (*model.Pipe, error)
	DeletePipe(user *model.User, pipeId int64) error
}

type SearchManager interface {
	Search(*data_source.DataSource) ([]*model.Item, error)
}

type ItemManager interface {
	Add(*model.User, *model.Item) (*model.Item, error)
	Update(*model.User, int64, *model.Item) (*model.Item, error)
	Delete(*model.User, int64) error
}

type MediaManager interface {
	Create(*model.Item, *model.Media)
	Delete(*model.Item, *model.Media)
}

type ServiceManager interface {
	Connect(*model.Token) error
	Disconnect(*model.Service, string) error
}

type StatManager interface {
}

type UserManager interface {
	Get() (*model.User, error)
	Create(*model.User) error
	Delete(*model.User) error

	Token(*model.User) (string, error)
}

type PaymentManager interface {
	Plans() []*model.Plan
	Pay(*model.User, *model.Plan, *appstore.IAPRequest) error
}

type FeedbackManager interface {
	Create(string, *model.User) error
}
