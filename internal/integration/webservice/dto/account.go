package dto

import "github.com/brienze1/initializr/internal/domain/entity"

type Account struct {
	Login string `json:"login"`
}

func (a Account) ToEntity() entity.Account {
	return entity.Account{Login: a.Login}
}
