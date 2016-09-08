package channel

import (
	"bitbucket.org/epicglue/api/manager"
	"bitbucket.org/epicglue/api/model"
	r "gopkg.in/dancannon/gorethink.v2"
)

type Manager struct {
	session *r.Session
	user    *model.User
}

func NewChannelManager(session *r.Session, user *model.User) manager.Channel {
	return &Manager{
		session: session,
		user:    user,
	}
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
