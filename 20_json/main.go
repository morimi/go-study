package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type RequestJSON struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ResponseJSON struct {
	Message string
	Status  int
}

func main() {
	http.HandleFunc("/json", handleJSON)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("サーバーの起動に失敗:", err)
	}
}

func handleJSON(w http.ResponseWriter, r *http.Request) {
	var requestJSON RequestJSON
	json.NewDecoder(r.Body).Decode(&requestJSON)

	fmt.Println(requestJSON)

	resJson := ResponseJSON{"JSONを返却", 200}
	fmt.Println(resJson)

	res, err := json.Marshal(resJson)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-Type", "application/json")
	w.Write(res)
}
