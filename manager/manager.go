package manager

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"bitbucket.org/epicglue/api/connection/index/elasticsearch"
	"bitbucket.org/epicglue/api/item/data_source"
	"bitbucket.org/epicglue/api/model"
	"github.com/dogenzaka/go-iap/appstore"
	"github.com/jinzhu/gorm"
)

type DataManager interface {
	Channels(user *model.User) ([]model.Channel, error)
	Channel(user *model.User, channelId int64) (*model.Channel, error)
	CreateChannel(user *model.User, groupName string, name string, description *string) (*model.Channel, error)
	UpdateChannel(user *model.User, channelId int64, groupName string, name string, description *string) (*model.Channel, error)
	DeleteChannel(user *model.User, channelId int64) error

	Pipes(user *model.User) ([]model.Pipe, error)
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
	Connect(*model.User, *model.Token) error
	Disconnect(*model.User, *model.Service, string) error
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

type Manager struct {
	data     DataManager
	search   SearchManager
	item     ItemManager
	media    MediaManager
	service  ServiceManager
	stat     StatManager
	user     UserManager
	payment  PaymentManager
	feedback FeedbackManager

	db *gorm.DB
	es *elasticsearch.Elasticsearch
}

func NewManager() *Manager {
	return &Manager{
		db: postgres.NewPostgres(),
		es: elasticsearch.NewElasticsearch(),
	}
}

func NewManagerWithConnectors(db *gorm.DB, es *elasticsearch.Elasticsearch) *Manager {
	return &Manager{
		db: db,
		es: es,
	}
}

func (m *Manager) Data() DataManager {
	if m.data == nil {
		m.data = DefaultDataManager{
			db: m.db,
		}
	}

	return m.data
}

func (m *Manager) Search() SearchManager {
	if m.search == nil {
		m.search = DefaultSearchManager{
			es: m.es,
		}
	}

	return m.search
}

func (m *Manager) Item() ItemManager {
	if m.item == nil {
		m.item = DefaultItemManager{
			db: m.db,
		}
	}

	return m.item
}
