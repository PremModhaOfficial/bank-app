package stores

import (
	"bank-app/models"
	"testing"
)

func TestUserStore_AddUser(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() (*UserStore, *models.User)
		expected bool
	}{
		{
			name: "add user to empty store",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				return &us, user
			},
			expected: true,
		},
		{
			name: "add different users to store",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user1 := models.NewUser("John", "Doe", "password123")
				us[&user1.ID] = &UserStoreEntry{user: user1}
				user2 := models.NewUser("Jane", "Smith", "password456")
				return &us, user2
			},
			expected: true,
		},
		{
			name: "add same user twice fails",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				us[&user.ID] = &UserStoreEntry{user: user}
				return &us, user
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, user := tt.setup()
			result := store.AddUser(user)
			if result != tt.expected {
				t.Errorf("AddUser() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUserStore_UpdateUser(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() (*UserStore, *models.User)
		expected bool
	}{
		{
			name: "update existing user",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				us[&user.ID] = &UserStoreEntry{user: user}
				return &us, user
			},
			expected: true,
		},
		{
			name: "update non-existing user fails",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				return &us, user
			},
			expected: false,
		},
		{
			name: "update user in empty store fails",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("Jane", "Smith", "password456")
				return &us, user
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, user := tt.setup()
			result := store.UpadateUser(user)
			if result != tt.expected {
				t.Errorf("UpadateUser() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUserStore_RemoveUser(t *testing.T) {
	tests := []struct {
		name     string
		setup    func() (*UserStore, *models.User)
		expected bool
	}{
		{
			name: "remove existing user",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				us[&user.ID] = &UserStoreEntry{user: user}
				return &us, user
			},
			expected: true,
		},
		{
			name: "remove non-existing user fails",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("John", "Doe", "password123")
				return &us, user
			},
			expected: false,
		},
		{
			name: "remove from empty store fails",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user := models.NewUser("Jane", "Smith", "password456")
				return &us, user
			},
			expected: false,
		},
		{
			name: "remove user leaves store with other users",
			setup: func() (*UserStore, *models.User) {
				us := make(UserStore)
				user1 := models.NewUser("John", "Doe", "password123")
				user2 := models.NewUser("Jane", "Smith", "password456")
				us[&user1.ID] = &UserStoreEntry{user: user1}
				us[&user2.ID] = &UserStoreEntry{user: user2}
				return &us, user1
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, user := tt.setup()
			result := store.RemoveUser(user)
			if result != tt.expected {
				t.Errorf("RemoveUser() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUserStore_RemoveUser_VerifyDeletion(t *testing.T) {
	us := make(UserStore)
	user := models.NewUser("John", "Doe", "password123")
	us[&user.ID] = &UserStoreEntry{user: user}

	initialLen := len(us)
	us.RemoveUser(user)

	if len(us) != initialLen-1 {
		t.Errorf("Store length after removal = %d, want %d", len(us), initialLen-1)
	}
}

func TestUserStore_AddUser_VerifyEntry(t *testing.T) {
	us := make(UserStore)
	user := models.NewUser("John", "Doe", "password123")

	us.AddUser(user)

	entry, exists := us[&user.ID]
	if !exists {
		t.Error("User entry should exist after AddUser")
	}
	if entry.user != user {
		t.Error("Stored user should match the added user")
	}
}
