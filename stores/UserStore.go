// Package stores
package stores

import "bank-app/models"

type (
	UserStoreEntry struct {
		user *models.User
	}
	UserStore map[*string]*UserStoreEntry
)

func (us *UserStore) UpadateUser(user *models.User) bool {
	us.init()
	if _, ok := (*us)[&user.ID]; !ok {
		return false
	}
	(*us)[&user.ID] = &UserStoreEntry{user: user}

	return true
}

func (us *UserStore) AddUser(user *models.User) bool {
	us.init()
	if _, ok := (*us)[&user.ID]; ok {
		return false
	}
	(*us)[&user.ID] = &UserStoreEntry{user: user}

	return true
}

func (us *UserStore) init() {
	if us != nil {
		return
	}
	us = new(UserStore)
}

func (us *UserStore) RemoveUser(user *models.User) bool {
	us.init()
	if _, ok := (*us)[&user.ID]; ok {
		delete(*us, &user.ID)
		return true
	}
	return false
}
