package models

type User struct {
	ID        string
	FirstName string
	LastName  string

	password string

	accounts map[string]*Account
}

func NewUser(firesName, lastName, password string) *User {
	return &User{
		ID:        string(GetID()),
		FirstName: firesName,
		LastName:  lastName,
		password:  password,
		accounts:  make(map[string]*Account),
	}
}

func (u *User) CreateAccount(initialAmount float64) (*Account, bool) {
	if u == nil {
		return nil, false
	}

	acc, created := NewAccount(u, initialAmount)
	u.accounts[acc.ID] = acc

	return acc, created
}

type UserAccountDetail struct {
	ID      string
	Balance float64
}

func (u *User) GetAccounts() []UserAccountDetail {
	userAccunts := make([]UserAccountDetail, len(u.accounts))

	accIndex := 0
	for k, v := range u.accounts {
		userAccunts[accIndex] = UserAccountDetail{
			ID:      k,
			Balance: v.Balance,
		}
		accIndex++
	}

	return userAccunts
}
