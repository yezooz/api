package user_manager

import (
	"github.com/yezooz/api/common/model"
)

func (m *DefaultUserManager) GetUser() *model.User {
	return m.user
}

func (m *DefaultUserManager) SetUser(user *model.User) {
	m.user = user
}
