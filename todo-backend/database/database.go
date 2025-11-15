package database

import (
	"log"
	"todo/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() *gorm.DB {
	dsn := "host=localhost user=postgres password=aravind@2003 dbname=todo port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	// var err error
	db, err := gorm.Open(postgres.Open(dsn))
	if err !=nil{
		log.Fatal("Failed to connect to database:",err)
	}
	db.AutoMigrate(&models.Todo{})
	DB = db
	return  DB

}
