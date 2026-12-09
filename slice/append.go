package main
import "fmt"

func main() {
	foods := []string{"momo", "pizza"}
	foods = append(foods, "chaumin")
	fmt.Println(foods)
}