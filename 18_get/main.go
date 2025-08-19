package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/query", handleQuery)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("サーバーの起動に失敗: %v", err)
	}
}

func handleQuery(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.URL.Query())

	name := r.URL.Query().Get("name")
	price := r.URL.Query().Get("price")

	fmt.Println(name, price)

	fmt.Fprint(w, name, ":", price)
}
