package service

import (
	"net/url"

	"github.com/LynxSumit/Clipr/repository"
	"github.com/LynxSumit/Clipr/utils"
)

type URLService struct {
	repo *repository.URLRepository
}

func NewURLService(r *repository.URLRepository) *URLService {
	return &URLService{r}
}

func (u *URLService) Shorten(long_String string) (string, error) {
	_, er := url.ParseRequestURI(long_String)

	if er != nil {
		return "", er
	}

	var id string
	var err error
	for i := 0; i < 10; i++ {
		id = utils.GenerateCode(6)
		err = u.repo.Save(id, long_String)
		if err == nil {
			return id, nil
		}
	}
	return "", err
}

func (u *URLService) Get(code string) (string, error) {
	long_string, err := u.repo.Get(code)
	if err != nil {
		return "", err
	}
	return long_string, nil
}
