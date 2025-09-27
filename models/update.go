package models

import (
	"errors"

	"gorm.io/gorm"
)

// Removed unused update struct to resolve the compile error

// UpdateUserProfile updates user's email, phone, and address by ID
func UpdateUserProfile(db *gorm.DB, userID, email, phone, address string) (*User, error) {
	var user User
	if err := db.First(&user, "id = ?", userID).Error; err != nil {
		return nil, errors.New("user not found")
	}

	user.Email = email
	user.Phone = phone
	user.Address = address

	if err := db.Save(&user).Error; err != nil {
		return nil, errors.New("failed to update user")
	}

	return &user, nil
}
