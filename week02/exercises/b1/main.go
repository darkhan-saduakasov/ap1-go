package main

import "fmt"

type Member struct {
	ID    int
	Name  string
	Email string
}

func main() {
	m1 := Member{ID: 1, Name: "Darkhan", Email: "darkhan@example.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Aidar"
	m2.Email = "aidar@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)
}
