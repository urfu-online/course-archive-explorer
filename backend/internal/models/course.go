package models

import "gorm.io/gorm"

// CourseRecord stores uploaded OLX course metadata and parsed tree JSON.
type CourseRecord struct {
	gorm.Model
	UserID      uint   `gorm:"index;not null"`
	DisplayName string `gorm:"not null"`
	Org         string
	CourseID    string
	StoragePath string `gorm:"not null"`
	ParsedTree  []byte `gorm:"type:json"`
}
