package main

import (
	"fmt"
	"net/http"
)

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "https://example.com", http.StatusFound)
}

func main() {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Паника перехвачена: ", r)
		}
	}()

	http.HandleFunc("/go", redirectHandler)
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		panic(err)
	}
}
