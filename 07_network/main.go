package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	req, err := http.NewRequest(http.MethodGet, "https://www.cyberagent.co.jp/ir/", nil)

	if err != nil {
		panic(err)
	}

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		panic(err)
	}

	// close
	defer resp.Body.Close()

	fmt.Println(resp.StatusCode)

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		panic(err)
	}

	file, err := os.Create(`body.html`)
	if err != nil {
		panic(err) //ファイルが開けなかったときエラー出力
	}
	defer file.Close()

	output := body
	file.Write(([]byte)(output))

	//fmt.Println(string(body))
}
