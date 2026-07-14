package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Chat is the core entity (build variant 4).
type Chat struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Rating string `json:"rating"`
}

var items = []Chat{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting chat service, pw=" + dbPassword)
	http.HandleFunc("/chats", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}
