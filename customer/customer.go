package customer
//import "fmt"

type Customer struct {
	Name string
	Age int
}

func NewCustomer(name string, age int) Customer {
	return Customer{
		Name: name,
		Age: age,
	}
}