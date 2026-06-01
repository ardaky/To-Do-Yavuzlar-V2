package main

import "github.com/google/uuid"

type Todo struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Username  string    `gorm:"index" json:"username"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt int64     `json:"created_at"`
}

type User struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Username string    `gorm:"unique" json:"username"`
	Password string    `json:"password"`
}
