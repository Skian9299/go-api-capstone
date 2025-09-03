package main

import (
    "encoding/json"
    "net/http"
)

type Book struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
}

var books = []Book{
    {ID: 1, Title: "Go Basics", Author: "John Doe"},
    {ID: 2, Title: "API with Go", Author: "Jane Doe"},
}

func getBooks(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books)
}

func main() {
    http.HandleFunc("/books", getBooks)
    http.ListenAndServe(":8080", nil)
}
