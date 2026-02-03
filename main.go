package main

import (
	database "crud/config"
	"database/sql"
	"fmt"
)

var db *sql.DB

func main() {

	db = database.DbConnection()

	fmt.Println("mysql database connected successfully:")
}
