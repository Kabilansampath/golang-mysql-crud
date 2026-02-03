package main

import (
	database "crud/config"
	"crud/controllers"
	"crud/routes"
	"database/sql"
	"fmt"
	"net/http"
)

var db *sql.DB

func main() {

	db = database.DbConnection()

	controllers.TableMigartion(db)

	fmt.Println("mysql database connected successfully:")

	routes.Routes()

	http.ListenAndServe(":8080", nil)
}
