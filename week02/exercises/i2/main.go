package main

import "fmt"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

func byAuthor(books []Book) map[string][]Book {
	result := make(map[string][]Book)
	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}
	return result
}

func main() {
	books := []Book{
		{Title: "Book One", Author: "Alex"},
		{Title: "Book Two", Author: "Dana"},
		{Title: "Book Three", Author: "Alex"},
	}
	for _, b := range byAuthor(books)["Alex"] {
		fmt.Println(b.Title)
	}
}
