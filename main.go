package main

import (
	//"fmt"
	"fmt"
	"golang-learning/customer"
)
func main(){
	man := customer.NewCustomer("UNIIQUE", 24)
	fmt.Println(man)
}