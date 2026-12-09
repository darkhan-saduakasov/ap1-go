package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	periods := []int{14, 0, -3, 45}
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
