package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func DbConnection() *sql.DB {

	err := godotenv.Load()
	if err != nil {
		fmt.Printf("env file not loaded %v", err)
	}

	cfg := mysql.NewConfig()

	cfg.User = os.Getenv("DB_User")

	cfg.Passwd = os.Getenv("DB_Password")

	cfg.Net = "tcp"

	cfg.Addr = os.Getenv("DB_Address")

	cfg.DBName = os.Getenv("DB_Name")

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatalf("database credentials missing %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("database connection failed %v", err)
	}

	return db

}
