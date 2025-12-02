// Package models
package models

import (
	"sync"
)

type Account struct {
	ID      string
	user    *User
	Balance float64

	sync.Mutex
}

func NewAccount(u *User, balance float64) (*Account, bool) {
	if u == nil {
		return nil, false
	}
	return &Account{
		ID:      string(GetID()),
		user:    u,
		Balance: balance,
		Mutex:   sync.Mutex{},
	}, true
}

func (a *Account) AddAmount(amount float64) (float64, bool) {
	if amount < 0 {
		return a.Balance, false
	}
	a.Lock()
	defer a.Unlock()
	a.Balance += amount

	return a.Balance, true
}

func (a *Account) SubstractAmount(amount float64) (float64, bool) {
	if amount < 0 {
		return a.Balance, false
	}

	a.Lock()
	defer a.Unlock()
	if a.Balance < amount {
		return a.Balance, false
	}

	a.Balance -= amount

	return a.Balance, true
}

func TransferAmount(amount float64, from, to *Account) bool {
	// sub the amount
	_, ok := from.SubstractAmount(amount)

	if ok {
		to.AddAmount(amount)
		return true
	}

	return false
}
