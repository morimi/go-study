package main

import (
	"fmt"
	"sync"
	"time"
)

func exec1(wg *sync.WaitGroup) {
	fmt.Println("exec1")
	time.Sleep(time.Second * 1)
	wg.Done()
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	fn := func() {
		fmt.Println("fn")
		time.Sleep(time.Second * 1)
		wg.Done()
	}

	// 値渡しすればいいんだけどややこしいことになるから無名関数でやる方が楽らしい
	go exec1(&wg)

	go fn()

	wg.Wait()
	fmt.Println("main end")
}
