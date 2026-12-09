package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	var a, b, c int

	fmt.Println("Enter 3 numbers:")
	fmt.Scan(&a, &b, &c)

	periods := []int{a, b, c}
	reader := "teacher"
	defer fmt.Println("done, defer1")
	defer fmt.Println("done, closing report")
	for _, days := range periods {
		status, message := loan.ValidatePeriod(days)
		fmt.Println(days, status, message)
	}
	switch reader {
	case "Student":
		fmt.Println("Limit: 14 days")
	case "teacher":
		fmt.Println("Limit: 30 days")
	default:
		fmt.Println("Limit: 7 days")
	}

}
