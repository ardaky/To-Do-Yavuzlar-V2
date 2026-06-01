package main

import (
	"log"
	"net/http"
)

var gizliKey = []byte("yavuzlar_todo_kripto_anahtari_2026")

func main() {
	InitDB()

	http.HandleFunc("/api/v1/auth/register", register)
	http.HandleFunc("/api/v1/auth/login", login)
	http.HandleFunc("/api/v1/todos", TodoServis)
	http.HandleFunc("/api/v1/todos/", TodoServis)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
