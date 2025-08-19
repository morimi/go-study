package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v4/stdlib"
)

type RequestJSON struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type ResponseJSON struct {
	Message string
	Status  int
}

type Task struct {
	Id        int
	Title     string
	Content   string
	CreatedAt int16
	UpdatedAt int16
}

func main() {

	http.HandleFunc("/create", handleCreate)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("サーバーの起動に失敗:", err)
	}
}

func handleCreate(w http.ResponseWriter, r *http.Request) {
	var requestJSON RequestJSON
	json.NewDecoder(r.Body).Decode(&requestJSON)

	fmt.Println(requestJSON.Title)
	fmt.Println(requestJSON.Content)

	if requestJSON.Title == "" {
		http.Error(w, "タイトルが設定されていません", http.StatusInternalServerError)
		return
	}

	db, err := sql.Open("pgx", "postgres://admin:password@127.0.0.1:5432/pgdb?sslmode=disable")

	if err != nil {
		log.Print("Open Database Error!")
	}

	defer db.Close()

	// INSERT
	insert, err := db.Prepare("insert into tasks (title, content) values ($1, $2)")

	if err != nil {
		log.Fatal(err)
	}

	insert.Exec(requestJSON.Title, requestJSON.Content)

	resJson := ResponseJSON{"タスクを追加しました", 200}
	//fmt.Println(resJson)

	res, err := json.Marshal(resJson)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-Type", "application/json")
	w.Write(res)
}
