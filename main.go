package main

import (
"fmt"
"net/http"
)

func main() {
fmt.Println("Go Sample App")

http.HandleFunc("/", homeHandler)
http.HandleFunc("/api/hello", apiHandler)

fmt.Println("Server starting on :8080")
http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
fmt.Fprintf(w, "Hello from Go!")
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
fmt.Fprintf(w, `{"message": "Hello API"}`)
}

func calculate(a, b int) int {
return a + b
}
