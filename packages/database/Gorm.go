package database

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

type Database struct {
	Log logcontract.Logger
	DB  *gorm.DB
}

func (db *Database) InitGorm() {
	db.Log.Info("Connecting to database")

	var (
		host     = os.Getenv("DB_HOST")
		user     = os.Getenv("DB_USER")
		port     = os.Getenv("DB_PORT")
		password = os.Getenv("DB_PASSWORD")
		name     = os.Getenv("DB_NAME")
		ssl      = os.Getenv("DB_SSL")
	)
	pg := postgres.New(postgres.Config{
		DSN: fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", host, port, user, password, name, ssl),
	})
	err := error(nil)
	db.DB, err = gorm.Open(pg, &gorm.Config{})
	if err != nil {
		db.Log.Error("Error connecting to database", err)
	}

	db.Log.Info("Connected to database")
}
