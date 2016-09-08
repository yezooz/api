package manager

import "bitbucket.org/epicglue/api/model"

type Feedback interface {
	Create(string, *model.User) error
}
