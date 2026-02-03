package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
)

var DB *sql.DB

type User struct {
	Id    int
	Name  string
	Email string
	Age   int
}

func TableMigartion(db *sql.DB) {

	DB = db

	_, err := DB.Exec("create table if not exists users (id int not null auto_increment primary key,name varchar(50),email varchar(50),age int)")
	if err != nil {
		fmt.Println("table creation", err)
	}
}

func List(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("content-type", "application/json")

	var users []User

	rows, err := DB.Query("Select * from users")
	if err != nil {
		fmt.Println("data not fetched", err)
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.Id, &user.Name, &user.Email, &user.Age); err != nil {
			fmt.Println("data not scanned", err)
		}
		users = append(users, user)
	}

	json.NewEncoder(w).Encode(users)
}

func Create(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("content-type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, "only post method", http.StatusMethodNotAllowed)
		return
	}

	username := r.PostFormValue("name")

	email := r.PostFormValue("email")

	age := r.PostFormValue("age")

	_, err := DB.Exec("insert into users (name,email,age) values (?,?,?)", username, email, age)
	if err != nil {
		fmt.Println("data not created", err)
		json.NewEncoder(w).Encode("data not created")
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"data created successfully": username,
	})

}
