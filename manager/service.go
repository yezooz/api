package manager

import "bitbucket.org/epicglue/api/model"

type Service interface {
	Connect(*model.Token) error
	Disconnect(*model.Service, string) error
}
