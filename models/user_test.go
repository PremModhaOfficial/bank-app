package models

import (
	"testing"
)

func TestNewUser(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		password  string
		// Expectations
		wantNil       bool
		wantFirstName string
		wantLastName  string
	}{
		{
			name:          "valid inputs with normal names",
			firstName:     "John",
			lastName:      "Doe",
			password:      "securePassword123",
			wantNil:       false,
			wantFirstName: "John",
			wantLastName:  "Doe",
		},
		{
			name:          "valid inputs with single character names",
			firstName:     "J",
			lastName:      "D",
			password:      "p",
			wantNil:       false,
			wantFirstName: "J",
			wantLastName:  "D",
		},
		{
			name:          "empty first name",
			firstName:     "",
			lastName:      "Doe",
			password:      "password",
			wantNil:       false,
			wantFirstName: "",
			wantLastName:  "Doe",
		},
		{
			name:          "empty last name",
			firstName:     "John",
			lastName:      "",
			password:      "password",
			wantNil:       false,
			wantFirstName: "John",
			wantLastName:  "",
		},
		{
			name:          "empty password",
			firstName:     "John",
			lastName:      "Doe",
			password:      "",
			wantNil:       false,
			wantFirstName: "John",
			wantLastName:  "Doe",
		},
		{
			name:          "all empty strings",
			firstName:     "",
			lastName:      "",
			password:      "",
			wantNil:       false,
			wantFirstName: "",
			wantLastName:  "",
		},
		{
			name:          "special characters in names",
			firstName:     "John-Paul",
			lastName:      "O'Connor",
			password:      "p@ssw0rd!",
			wantNil:       false,
			wantFirstName: "John-Paul",
			wantLastName:  "O'Connor",
		},
		{
			name:          "unicode characters in names",
			firstName:     "Jose",
			lastName:      "Garcia",
			password:      "password123",
			wantNil:       false,
			wantFirstName: "Jose",
			wantLastName:  "Garcia",
		},
		{
			name:          "names with spaces",
			firstName:     "Mary Jane",
			lastName:      "Watson Parker",
			password:      "spider",
			wantNil:       false,
			wantFirstName: "Mary Jane",
			wantLastName:  "Watson Parker",
		},
		{
			name:          "names with numbers",
			firstName:     "User123",
			lastName:      "Test456",
			password:      "pass789",
			wantNil:       false,
			wantFirstName: "User123",
			wantLastName:  "Test456",
		},
		{
			name:          "very long names",
			firstName:     "Bartholomew Christopher Alexander",
			lastName:      "Worthington-Montgomery-Fitzgerald",
			password:      "verylongpasswordthatexceedsnormallimits",
			wantNil:       false,
			wantFirstName: "Bartholomew Christopher Alexander",
			wantLastName:  "Worthington-Montgomery-Fitzgerald",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewUser(tt.firstName, tt.lastName, tt.password)

			if tt.wantNil {
				if got != nil {
					t.Errorf("NewUser() = %v, want nil", got)
				}
				return
			}

			if got == nil {
				t.Fatal("NewUser() returned nil, want non-nil User")
			}

			// Verify ID is set (should be non-empty string from GetID)
			if got.ID == "" {
				t.Error("NewUser() ID is empty, want non-empty string")
			}

			// Verify FirstName
			if got.FirstName != tt.wantFirstName {
				t.Errorf("NewUser() FirstName = %q, want %q", got.FirstName, tt.wantFirstName)
			}

			// Verify LastName
			if got.LastName != tt.wantLastName {
				t.Errorf("NewUser() LastName = %q, want %q", got.LastName, tt.wantLastName)
			}

			// Verify accounts map is initialized (not nil)
			if got.accounts == nil {
				t.Error("NewUser() accounts map is nil, want initialized map")
			}

			// Verify accounts map is empty
			if len(got.accounts) != 0 {
				t.Errorf("NewUser() accounts map length = %d, want 0", len(got.accounts))
			}
		})
	}
}

func TestUser_CreateAccount(t *testing.T) {
	tests := []struct {
		name          string
		user          *User
		initialAmount float64
		wantAccount   bool
		wantCreated   bool
		wantBalance   float64
	}{
		{
			name:          "nil receiver returns nil and false",
			user:          nil,
			initialAmount: 100.0,
			wantAccount:   false,
			wantCreated:   false,
			wantBalance:   0,
		},
		{
			name: "valid user with positive initial amount",
			user: &User{
				ID:        "1",
				FirstName: "John",
				LastName:  "Doe",
				password:  "password",
				accounts:  make(map[string]*Account),
			},
			initialAmount: 1000.50,
			wantAccount:   true,
			wantCreated:   true,
			wantBalance:   1000.50,
		},
		{
			name: "valid user with zero initial amount",
			user: &User{
				ID:        "2",
				FirstName: "Jane",
				LastName:  "Smith",
				password:  "password",
				accounts:  make(map[string]*Account),
			},
			initialAmount: 0.0,
			wantAccount:   true,
			wantCreated:   true,
			wantBalance:   0.0,
		},
		{
			name: "valid user with negative initial amount",
			user: &User{
				ID:        "3",
				FirstName: "Bob",
				LastName:  "Wilson",
				password:  "password",
				accounts:  make(map[string]*Account),
			},
			initialAmount: -500.0,
			wantAccount:   true,
			wantCreated:   true,
			wantBalance:   -500.0,
		},
		{
			name: "valid user with large initial amount",
			user: &User{
				ID:        "4",
				FirstName: "Rich",
				LastName:  "Person",
				password:  "password",
				accounts:  make(map[string]*Account),
			},
			initialAmount: 1000000000.99,
			wantAccount:   true,
			wantCreated:   true,
			wantBalance:   1000000000.99,
		},
		{
			name: "valid user with fractional amount",
			user: &User{
				ID:        "5",
				FirstName: "Penny",
				LastName:  "Saver",
				password:  "password",
				accounts:  make(map[string]*Account),
			},
			initialAmount: 0.01,
			wantAccount:   true,
			wantCreated:   true,
			wantBalance:   0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, created := tt.user.CreateAccount(tt.initialAmount)

			// Verify created flag
			if created != tt.wantCreated {
				t.Errorf("CreateAccount() created = %v, want %v", created, tt.wantCreated)
			}

			// Verify account returned or not
			if tt.wantAccount {
				if got == nil {
					t.Fatal("CreateAccount() returned nil account, want non-nil")
				}

				// Verify account has an ID
				if got.ID == "" {
					t.Error("CreateAccount() account ID is empty, want non-empty string")
				}

				// Verify balance
				if got.Balance != tt.wantBalance {
					t.Errorf("CreateAccount() account Balance = %v, want %v", got.Balance, tt.wantBalance)
				}

				// Verify account is added to user's accounts map
				if tt.user != nil {
					if _, exists := tt.user.accounts[got.ID]; !exists {
						t.Error("CreateAccount() account not added to user's accounts map")
					}
				}
			} else {
				if got != nil {
					t.Errorf("CreateAccount() returned account = %v, want nil", got)
				}
			}
		})
	}
}

func TestUser_CreateAccount_MultipleAccounts(t *testing.T) {
	user := &User{
		ID:        "1",
		FirstName: "John",
		LastName:  "Doe",
		password:  "password",
		accounts:  make(map[string]*Account),
	}

	// Create multiple accounts for the same user
	acc1, created1 := user.CreateAccount(100.0)
	acc2, created2 := user.CreateAccount(200.0)
	acc3, created3 := user.CreateAccount(300.0)

	// Verify all accounts were created
	if !created1 || !created2 || !created3 {
		t.Error("Failed to create one or more accounts")
	}

	// Verify all accounts exist
	if acc1 == nil || acc2 == nil || acc3 == nil {
		t.Fatal("One or more accounts are nil")
	}

	// Verify all accounts have unique IDs
	if acc1.ID == acc2.ID || acc2.ID == acc3.ID || acc1.ID == acc3.ID {
		t.Error("Account IDs are not unique")
	}

	// Verify user has 3 accounts
	if len(user.accounts) != 3 {
		t.Errorf("User has %d accounts, want 3", len(user.accounts))
	}

	// Verify each account is in the map
	if _, exists := user.accounts[acc1.ID]; !exists {
		t.Error("Account 1 not found in user's accounts map")
	}
	if _, exists := user.accounts[acc2.ID]; !exists {
		t.Error("Account 2 not found in user's accounts map")
	}
	if _, exists := user.accounts[acc3.ID]; !exists {
		t.Error("Account 3 not found in user's accounts map")
	}
}

func TestUser_GetAccounts(t *testing.T) {
	tests := []struct {
		name             string
		setupUser        func() *User
		wantLength       int
		wantTotalBalance float64
	}{
		{
			name: "empty accounts returns empty slice",
			setupUser: func() *User {
				return &User{
					ID:        "1",
					FirstName: "John",
					LastName:  "Doe",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
			},
			wantLength:       0,
			wantTotalBalance: 0,
		},
		{
			name: "single account",
			setupUser: func() *User {
				u := &User{
					ID:        "2",
					FirstName: "Jane",
					LastName:  "Smith",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
				u.accounts["acc1"] = &Account{
					ID:      "acc1",
					user:    u,
					Balance: 500.0,
				}
				return u
			},
			wantLength:       1,
			wantTotalBalance: 500.0,
		},
		{
			name: "multiple accounts",
			setupUser: func() *User {
				u := &User{
					ID:        "3",
					FirstName: "Bob",
					LastName:  "Wilson",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
				u.accounts["acc1"] = &Account{
					ID:      "acc1",
					user:    u,
					Balance: 100.0,
				}
				u.accounts["acc2"] = &Account{
					ID:      "acc2",
					user:    u,
					Balance: 200.0,
				}
				u.accounts["acc3"] = &Account{
					ID:      "acc3",
					user:    u,
					Balance: 300.0,
				}
				return u
			},
			wantLength:       3,
			wantTotalBalance: 600.0,
		},
		{
			name: "accounts with zero balance",
			setupUser: func() *User {
				u := &User{
					ID:        "4",
					FirstName: "Zero",
					LastName:  "Balance",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
				u.accounts["acc1"] = &Account{
					ID:      "acc1",
					user:    u,
					Balance: 0.0,
				}
				u.accounts["acc2"] = &Account{
					ID:      "acc2",
					user:    u,
					Balance: 0.0,
				}
				return u
			},
			wantLength:       2,
			wantTotalBalance: 0.0,
		},
		{
			name: "accounts with negative balance",
			setupUser: func() *User {
				u := &User{
					ID:        "5",
					FirstName: "Debt",
					LastName:  "Owner",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
				u.accounts["acc1"] = &Account{
					ID:      "acc1",
					user:    u,
					Balance: -100.0,
				}
				u.accounts["acc2"] = &Account{
					ID:      "acc2",
					user:    u,
					Balance: 300.0,
				}
				return u
			},
			wantLength:       2,
			wantTotalBalance: 200.0,
		},
		{
			name: "accounts with fractional balances",
			setupUser: func() *User {
				u := &User{
					ID:        "6",
					FirstName: "Penny",
					LastName:  "Counter",
					password:  "password",
					accounts:  make(map[string]*Account),
				}
				u.accounts["acc1"] = &Account{
					ID:      "acc1",
					user:    u,
					Balance: 0.01,
				}
				u.accounts["acc2"] = &Account{
					ID:      "acc2",
					user:    u,
					Balance: 0.99,
				}
				return u
			},
			wantLength:       2,
			wantTotalBalance: 1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := tt.setupUser()
			got := user.GetAccounts()

			// Verify length
			if len(got) != tt.wantLength {
				t.Errorf("GetAccounts() returned %d accounts, want %d", len(got), tt.wantLength)
			}

			// Calculate total balance from returned accounts
			var totalBalance float64
			for _, acc := range got {
				totalBalance += acc.Balance
			}

			// Verify total balance
			if totalBalance != tt.wantTotalBalance {
				t.Errorf("GetAccounts() total balance = %v, want %v", totalBalance, tt.wantTotalBalance)
			}

			// Verify each returned account detail matches the original
			for _, detail := range got {
				originalAcc, exists := user.accounts[detail.ID]
				if !exists {
					t.Errorf("GetAccounts() returned account with ID %q that doesn't exist in user's accounts", detail.ID)
					continue
				}
				if detail.Balance != originalAcc.Balance {
					t.Errorf("GetAccounts() account %q balance = %v, want %v", detail.ID, detail.Balance, originalAcc.Balance)
				}
			}
		})
	}
}

func TestUser_GetAccounts_VerifyAccountDetails(t *testing.T) {
	// Setup user with known accounts
	user := &User{
		ID:        "1",
		FirstName: "Test",
		LastName:  "User",
		password:  "password",
		accounts:  make(map[string]*Account),
	}

	expectedAccounts := map[string]float64{
		"savings":  1000.50,
		"checking": 2500.75,
		"reserve":  500.00,
	}

	for id, balance := range expectedAccounts {
		user.accounts[id] = &Account{
			ID:      id,
			user:    user,
			Balance: balance,
		}
	}

	// Get accounts
	got := user.GetAccounts()

	// Verify length
	if len(got) != len(expectedAccounts) {
		t.Fatalf("GetAccounts() returned %d accounts, want %d", len(got), len(expectedAccounts))
	}

	// Create a map from results for easier verification
	resultMap := make(map[string]float64)
	for _, detail := range got {
		resultMap[detail.ID] = detail.Balance
	}

	// Verify each expected account is present with correct balance
	for id, expectedBalance := range expectedAccounts {
		actualBalance, exists := resultMap[id]
		if !exists {
			t.Errorf("GetAccounts() missing account with ID %q", id)
			continue
		}
		if actualBalance != expectedBalance {
			t.Errorf("GetAccounts() account %q balance = %v, want %v", id, actualBalance, expectedBalance)
		}
	}
}

func TestUser_GetAccounts_EmptyAccountsMapNotNil(t *testing.T) {
	user := &User{
		ID:        "1",
		FirstName: "Empty",
		LastName:  "User",
		password:  "password",
		accounts:  make(map[string]*Account),
	}

	got := user.GetAccounts()

	// Should return an empty slice, not nil
	if got == nil {
		t.Error("GetAccounts() returned nil, want empty slice")
	}

	if len(got) != 0 {
		t.Errorf("GetAccounts() returned %d accounts, want 0", len(got))
	}
}
