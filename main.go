package main

import (
    "fmt"
    "log"
    "net/http"
    "time"
)

func handler(w http.ResponseWriter, r *http.Request) {
    now := time.Now().Format(time.RFC1123)
    fmt.Fprintf(w, "Current date & time: %s\n", now)
}

func main() {
    http.HandleFunc("/", handler)
    log.Println("listening on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}