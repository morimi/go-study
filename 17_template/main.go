package main

import (
	"log"
	"net/http"
	"text/template"
)

type TemplateIndex struct {
	Title string // 大文字から初めてパブリックに
	Body  string
}

func main() {

	http.HandleFunc("/", handlerIndex)

	http.HandleFunc("/ping", handlerPong)

	err := http.ListenAndServe(":8080", nil) // サーバーとして応答するポートの設定

	if err != nil {
		panic(err)
	}
}

func defaultTeamplate(w http.ResponseWriter, title string, body string) {
	t, err := template.ParseFiles("index.html")

	if err != nil {
		log.Fatalf("テンプレートエラー: %v", err)
	}

	templateIndex := TemplateIndex{title, body}

	if err := t.Execute(w, templateIndex); err != nil {
		log.Fatalf("テンプレート埋め込みエラー: %v", err)
	}
}

func handlerIndex(w http.ResponseWriter, r *http.Request) {
	defaultTeamplate(w, "Home", "<p>HTML Top Page</p><p><a href='/ping'>Ping</a></p>")
}

func handlerPong(w http.ResponseWriter, r *http.Request) {
	defaultTeamplate(w, "Pong", "<p>Pong</p><p><a href='/'>Home</a></p>")
}
