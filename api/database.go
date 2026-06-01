package main

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func InitDB() {
	dsn := "host=postgres_db port=5432 user=user password=password dbname=todo_db sslmode=disable"
	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	err = db.AutoMigrate(&Todo{}, &User{})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Veri tabani baglantisi basarili !")
}
