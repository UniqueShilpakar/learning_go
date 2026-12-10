/*package main
import "fmt"

type Payment interface {
	Pay(amount int)
}
type Esewa struct{}
type Khalti struct{}
func (e Esewa) Pay(amount int){
	fmt.Println("paid:",amount, "using eswa")
}
func(k Khalti) Pay(amount int){
	fmt.Println("paid:", amount, "using khalti")
}
func main() {
	var payment Payment
	payment = Esewa{}
	 payment.Pay(500)

	 payment = Khalti{}
	 payment.Pay(1000)
}

the output is 
PS C:\golang\interfaces> go run .\interfaces.go
paid: 500 using eswa
paid: 1000 using khalti
*/

// using interface using functions 
package main
import "fmt"

type Payment interface{
	Pay(amount int)
}
type Cash struct{}
type Esewa struct{}
type Khalti struct{}

func(c Cash) Pay(amount int){
	fmt.Println("paid", amount, "using Cash")
}
func(e Esewa) Pay(amount int){
	fmt.Println("paid", amount, "using esewa")
}
func(k Khalti) Pay(amount int){
	fmt.Println("paid", amount, "using khalti")
}
func processPayment(p Payment, amount int) {
    p.Pay(amount)
}

func main() {
	processPayment(Cash{}, 300)
    processPayment(Esewa{}, 500)
    processPayment(Khalti{}, 1000)

}