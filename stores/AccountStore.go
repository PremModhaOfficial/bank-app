package stores

import (
	"bank-app/models"
)

type AccountStore map[string]models.Account

func (as *AccountStore) Add(acc *models.Account) {
}
