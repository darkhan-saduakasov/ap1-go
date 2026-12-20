package main

import "fmt"

func main() {
	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		if !ok {
			fmt.Println(name + ": no such student")
		} else if score == 0 {
			fmt.Println(name + ": score 0 (present)")
		} else {
			fmt.Printf("%s: score %d\n", name, score)
		}
	}
}
