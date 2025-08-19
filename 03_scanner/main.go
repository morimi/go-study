package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Input X:")
	scanner.Scan()
	x := scanner.Text()

	// アンダーバーは未使用の変数用
	xInt, _ := strconv.Atoi(x)

	fmt.Print("Input Y:")
	scanner.Scan()
	y := scanner.Text()

	yInt, _ := strconv.Atoi(y)

	fmt.Printf("Total: %d\n", xInt+yInt)
}
