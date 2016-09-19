package channel

import (
	"bitbucket.org/epicglue/api/manager"
	"bitbucket.org/epicglue/api/model"
	"github.com/pkg/errors"
	r "gopkg.in/dancannon/gorethink.v2"
)

type Manager struct {
	session *r.Session
	user    *model.User
}

func NewChannelManager(session *r.Session, user *model.User) (manager.Channel, error) {
	if session == nil {
		return nil, errors.New("Active session is required")
	}

	if user == nil {
		return nil, errors.New("User is required")
	}

	return &Manager{
		session: session,
		user:    user,
	}, nil
}

func (m Manager) ById(channelId int64) (*model.Channel, error) {

}

func (m Manager) All() ([]model.Channel, error) {

}

func (m Manager) Create(groupName string, name string, description *string) (*model.Channel, error) {

}

func (m Manager) Update(channelId int64, groupName string, name string, description *string) (*model.Channel, error) {

}

func (m Manager) Delete(channelId int64) error {

}
