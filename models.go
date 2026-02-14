package main

import (
	"gorm.io/gorm"
)

// Todo representa la estructura de nuestra tabla en la DB
type Todo struct {
	gorm.Model         // Proporciona ID, CreatedAt, UpdatedAt, DeletedAt
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed" gorm:"default:false"`
}
