//error handling in go
//------------------------------
//go commomly returns errors as values instead of relying on exceptions
//and try catch

//1. how go handles error

/*package main 
import (
	"errors"
	 "fmt"
)
func findProduct(id int)(string, error){
	if id<=0 {
		return "", errors.New("invalid id")
	}
	return"momo", nil
}
func main() {
	product, err:= findProduct(0)
	if err!=nil{
		fmt.Println("error:", err)
		return
	}
	fmt.Println("product:", product)
}*/


