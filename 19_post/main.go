package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/form", handleForm)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("サーバーの起動に失敗: %v", err)
	}
}

func handleForm(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	form := r.PostForm

	key1 := form["key1"]
	key2 := form["key2"]
	key3, ok := form["key3"]

	if !ok {
		fmt.Println("key3は設定されていません")
	}

	fmt.Println(key1, key2, key3)

	fmt.Fprint(w, key1, "\n", key2, "\n", key3)
}
