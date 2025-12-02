package models

import (
	"testing"
)

var user User = User{
	ID:        "0",
	FirstName: "0",
	LastName:  "0",
	password:  "0",
	accounts:  nil,
}

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name string // Description of this test case
		// Named input parameters for target function.
		user         *User
		balance      float64
		want         *Account
		shouldCreate bool
	}{
		{
			name:         "null user will not create account",
			user:         nil,
			balance:      0,
			want:         nil,
			shouldCreate: false,
		},
		{
			name:         "normal case",
			user:         &user,
			balance:      1000,
			want:         &Account{Balance: 1000},
			shouldCreate: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, created := NewAccount(tt.user, tt.balance)

			if tt.shouldCreate != created {
				t.Errorf("NewAccount(), created = %v, want %v", created, tt.shouldCreate)
			}

			if tt.shouldCreate != false && tt.user.ID != got.user.ID && got.Balance == got.Balance {
				t.Errorf("NewAccount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccount_AddAmount(t *testing.T) {
	tests := []struct {
		name           string
		initialBalance float64
		amount         float64
		wantBalance    float64
		wantOk         bool
	}{
		{
			name:           "add positive amount",
			initialBalance: 100.0,
			amount:         50.0,
			wantBalance:    150.0,
			wantOk:         true,
		},
		{
			name:           "add zero amount",
			initialBalance: 100.0,
			amount:         0.0,
			wantBalance:    100.0,
			wantOk:         true,
		},
		{
			name:           "add negative amount rejected",
			initialBalance: 100.0,
			amount:         -30.0,
			wantBalance:    100.0,
			wantOk:         false,
		},
		{
			name:           "add large positive amount",
			initialBalance: 100.0,
			amount:         1000000.0,
			wantBalance:    1000100.0,
			wantOk:         true,
		},
		{
			name:           "add small fractional amount",
			initialBalance: 100.0,
			amount:         0.01,
			wantBalance:    100.01,
			wantOk:         true,
		},
		{
			name:           "add negative fractional amount rejected",
			initialBalance: 100.0,
			amount:         -0.01,
			wantBalance:    100.0,
			wantOk:         false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &Account{Balance: tt.initialBalance}
			gotBalance, gotOk := account.AddAmount(tt.amount)

			if gotOk != tt.wantOk {
				t.Errorf("AddAmount() ok = %v, want %v", gotOk, tt.wantOk)
			}
			if gotBalance != tt.wantBalance {
				t.Errorf("AddAmount() returned = %v, want %v", gotBalance, tt.wantBalance)
			}
			if account.Balance != tt.wantBalance {
				t.Errorf("AddAmount() balance = %v, want %v", account.Balance, tt.wantBalance)
			}
		})
	}
}

func TestAccount_SubstractAmount(t *testing.T) {
	tests := []struct {
		name           string
		initialBalance float64
		amount         float64
		wantBalance    float64
		wantOk         bool
	}{
		{
			name:           "sufficient balance",
			initialBalance: 100.0,
			amount:         30.0,
			wantBalance:    70.0,
			wantOk:         true,
		},
		{
			name:           "exact balance",
			initialBalance: 100.0,
			amount:         100.0,
			wantBalance:    0.0,
			wantOk:         true,
		},
		{
			name:           "insufficient balance",
			initialBalance: 50.0,
			amount:         100.0,
			wantBalance:    50.0,
			wantOk:         false,
		},
		{
			name:           "subtract zero",
			initialBalance: 100.0,
			amount:         0.0,
			wantBalance:    100.0,
			wantOk:         true,
		},
		{
			name:           "subtract negative amount rejected",
			initialBalance: 100.0,
			amount:         -30.0,
			wantBalance:    100.0,
			wantOk:         false,
		},
		{
			name:           "subtract negative fractional amount rejected",
			initialBalance: 100.0,
			amount:         -0.01,
			wantBalance:    100.0,
			wantOk:         false,
		},
		{
			name:           "subtract small fractional amount",
			initialBalance: 100.0,
			amount:         0.01,
			wantBalance:    99.99,
			wantOk:         true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account := &Account{Balance: tt.initialBalance}
			gotBalance, gotOk := account.SubstractAmount(tt.amount)

			if gotOk != tt.wantOk {
				t.Errorf("SubstractAmount() ok = %v, want %v", gotOk, tt.wantOk)
			}
			if gotBalance != tt.wantBalance {
				t.Errorf("SubstractAmount() returned = %v, want %v", gotBalance, tt.wantBalance)
			}
			if account.Balance != tt.wantBalance {
				t.Errorf("SubstractAmount() balance = %v, want %v", account.Balance, tt.wantBalance)
			}
		})
	}
}

func TestTransferAmount(t *testing.T) {
	tests := []struct {
		name            string
		fromBalance     float64
		toBalance       float64
		amount          float64
		wantOk          bool
		wantFromBalance float64
		wantToBalance   float64
	}{
		{
			name:            "valid transfer",
			fromBalance:     100.0,
			toBalance:       50.0,
			amount:          30.0,
			wantOk:          true,
			wantFromBalance: 70.0,
			wantToBalance:   80.0,
		},
		{
			name:            "insufficient funds",
			fromBalance:     20.0,
			toBalance:       50.0,
			amount:          100.0,
			wantOk:          false,
			wantFromBalance: 20.0,
			wantToBalance:   50.0,
		},
		{
			name:            "zero amount transfer",
			fromBalance:     100.0,
			toBalance:       50.0,
			amount:          0.0,
			wantOk:          true,
			wantFromBalance: 100.0,
			wantToBalance:   50.0,
		},
		{
			name:            "negative amount transfer rejected",
			fromBalance:     100.0,
			toBalance:       50.0,
			amount:          -30.0,
			wantOk:          false,
			wantFromBalance: 100.0,
			wantToBalance:   50.0,
		},
		{
			name:            "transfer exact balance",
			fromBalance:     100.0,
			toBalance:       50.0,
			amount:          100.0,
			wantOk:          true,
			wantFromBalance: 0.0,
			wantToBalance:   150.0,
		},
		{
			name:            "transfer fractional amount",
			fromBalance:     100.0,
			toBalance:       50.0,
			amount:          0.01,
			wantOk:          true,
			wantFromBalance: 99.99,
			wantToBalance:   50.01,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fromAccount := &Account{Balance: tt.fromBalance}
			toAccount := &Account{Balance: tt.toBalance}

			gotOk := TransferAmount(tt.amount, fromAccount, toAccount)

			if gotOk != tt.wantOk {
				t.Errorf("TransferAmount() = %v, want %v", gotOk, tt.wantOk)
			}
			if fromAccount.Balance != tt.wantFromBalance {
				t.Errorf("TransferAmount() from balance = %v, want %v", fromAccount.Balance, tt.wantFromBalance)
			}
			if toAccount.Balance != tt.wantToBalance {
				t.Errorf("TransferAmount() to balance = %v, want %v", toAccount.Balance, tt.wantToBalance)
			}
		})
	}
}
