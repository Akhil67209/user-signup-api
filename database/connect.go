package database

import (
	"log"

	"github.com/Akhil67209/user-signup-api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	d := "host=localhost user=postgres password=root dbname=mydb port=5432 sslmode=disable"
	var err error
	if DB, err = gorm.Open(postgres.Open(d), &gorm.Config{}); err != nil {
		log.Fatal("Failed to connect to DB", err)
	}

	if err = DB.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Failed to migrate user model", err)
	}

}
