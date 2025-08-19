package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func formatNumber(textNumber string) (int, error) {
	num, err := strconv.Atoi(textNumber)
	return num, err
}

func validateOperator(op string) bool {
	return op == "+" || op == "/" || op == "*" || op == "-"
}

func inputNumber(title string) int {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print(title)
	scanner.Scan()
	text := scanner.Text()

	xInt, xError := formatNumber(text)

	if xError != nil {
		fmt.Println("Error!")
		inputNumber(title)
	}

	return xInt
}

func inputOperator() string {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Input Operator:")
	scanner.Scan()
	text := scanner.Text()

	if !validateOperator(text) {
		fmt.Println("Error!")
		inputOperator()
	}

	return text
}

func main() {
	x := inputNumber("Input First Number:")
	o := inputOperator()
	y := inputNumber("Input Second Number:")

	switch o {
	case "+":
		fmt.Printf("Total: %d %s %d = %d \n", x, o, y, x+y)
	}

}
