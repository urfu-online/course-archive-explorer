package models

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// EnsureSeedUser creates a user with the given email and password if one does
// not already exist. Intended for use at startup via SEED_EMAIL/SEED_PASSWORD.
func EnsureSeedUser(db *gorm.DB, email, password string) {
	// Use Find+Limit instead of First to avoid GORM logging "record not found".
	var existing []User
	if err := db.Where("email = ?", email).Limit(1).Find(&existing).Error; err != nil {
		log.Printf("seed user check failed: %v", err)
		return
	}
	if len(existing) > 0 {
		log.Printf("seed user already exists: %s", email)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("seed user hash failed: %v", err)
		return
	}

	u := User{Email: email, PasswordHash: string(hash)}
	if err := db.Create(&u).Error; err != nil {
		log.Printf("seed user create failed: %v", err)
		return
	}
	log.Printf("seed user created: %s (id=%d)", email, u.ID)
}
