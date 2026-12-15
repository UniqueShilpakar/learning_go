package customer

type customer struct {
	Name string
	Age int
}
func NewCustomer(name string, age int) customer {
	return customer{
		Name: "Uniq",
		Age: 24,
	}
}