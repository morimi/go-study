package main

import (
	"flag"
	"fmt"
	"time"
)

func main() {
	// America/New_York とか
	var l = flag.String("location", "Asia/Tokyo", "Locationの入力")
	var d = flag.Int("day", 0, "日付の入力")

	// ここで変換
	flag.Parse()

	// Locationの設定
	jst, err := time.LoadLocation(*l)

	if err != nil {
		panic(err)
	}

	fmt.Println(*l, *d)
	fmt.Println(time.Now().In(jst).AddDate(0, 0, *d).Format("2006/01/02 15:04:05"))
}

// GOOS=windows GOARCH=amd64 go build -o main.exe main.go
// GOOS=darwing GOARCH=amd64 go build -o main main.go
