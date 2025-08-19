package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type payload struct {
	Text string `json:"text"`
}

func main() {
	postUrl := "https://hooks.slack.com/services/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"

	reqJson := payload{"Fire!🔥"}

	// JSON文字列に置き換える
	bJson, err := json.Marshal(reqJson)

	if err != nil {
		panic(err)
	}

	req, err := http.NewRequest(http.MethodPost, postUrl, bytes.NewBuffer(bJson))

	if err != nil {
		panic(err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		panic(err)
	}

	byteArry, err := io.ReadAll(resp.Body)

	if err != nil {
		panic(err)
	}

	fmt.Printf("%#v", string(byteArry))
}
