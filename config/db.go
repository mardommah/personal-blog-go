package config

import (
	"database/sql"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// load env

func DbLoad() *sql.DB {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbUser := os.Getenv("DBUSER")
	dbPass := os.Getenv("DBPASS")
	dbName := os.Getenv("DBNAME")

	dbCfg := mysql.NewConfig()

	dbCfg.User = dbUser
	dbCfg.Passwd = dbPass
	dbCfg.Addr = "127.0.0.1:3306"
	dbCfg.DBName = dbName

	// open database
	db, err := sql.Open("mysql", dbCfg.FormatDSN())
	if err != nil {
		panic(err)
	}

	return db

}
