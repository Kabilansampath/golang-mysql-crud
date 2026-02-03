package routes

import (
	"crud/controllers"
	"net/http"
)

func Routes() {

	http.HandleFunc("/list", controllers.List)

	http.HandleFunc("/create", controllers.Create)
}
