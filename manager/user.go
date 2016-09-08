package manager

import "bitbucket.org/epicglue/api/model"

type UserId int64

type User interface {
	Get() (*model.User, error)
	Create(*model.User) error
	Delete(UserId) error

	Token(*model.User) (string, error)
}
