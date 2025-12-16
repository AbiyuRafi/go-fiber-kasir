package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)	

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=admin123 dbname=db_kasir_fiber port=5432 sslmode=disable TimeZone=Asia/Jakarta"

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("gagal connect PostgreSQL")
	}

	DB = database
	log.Println("PostgreSQL connected")
}
