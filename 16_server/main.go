package main

import "net/http"

func main() {

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body := []byte("<html><head><title>Go Web service</title></head><body><p>HTML Top Page</p><p><a href='/ping'>Ping</a></p></body></html>")
		w.Write(body)
	})

	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		body := []byte("<html><head><title>Pong | Go Web service</title></head><body><p>Pong</p><p><a href='/'>Home</a></p></body></html>")
		w.Write(body)
	})

	err := http.ListenAndServe(":8080", nil) // サーバーとして応答するポートの設定

	if err != nil {
		panic(err)
	}
}
