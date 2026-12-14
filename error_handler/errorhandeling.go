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


//real example using (RMS) resturant management system
/*package main
import (
	"errors"
	"fmt"
)
func orderMomo(quantity int) (string, error){
	if quantity > 2 {
		return "", errors.New("not enough stock")
	}
	return"order placed succesfully", nil
}
func main() {
	result, err := orderMomo(5)
	if err!= nil{
		fmt.Println("Order failed", err)
	}
	fmt.Println(result)
}*/

//practice questions
//check age
/*package main
import (
	"errors"
	"fmt"
)
func checkAge(numbers int) (string, error){
	if numbers > 18 {
		return "", errors.New("most be 18 or older")
	}
	return"age is higher than 18", nil
}
func main() {
	result, err := checkAge(19)
	if err!= nil {
		fmt.Println("must be above 18", err)
	}
	fmt.Println(result)
}*/

//q2: valid invalid price
/*package main
import (
	"errors"
	"fmt"
)
func checkPrice(price int)(string, error){
	if price <= 0 {
		return " ", errors.New("invalid price")
	}
	return"valid price", nil
} 
func main() {
	result, err:= checkPrice(1200)
	if err != nil {
		fmt.Println("invalid price 1200", err)
	}
	fmt.Println(result)
}*/

//q3: customer id 

/*package main
import (
	"errors"
	"fmt"
)
func findCustomer(id int)(string, error){
	if id<0{
		return"", errors.New("invalid customer id")
	}else if 
		id == 404 {
			return"", errors.New("customer not found")
		
	}
	return "Unique", nil
}
func main() {
	restult, err:=findCustomer(66)
	if err!=nil {
		fmt.Println("invalid customer id",err)
	}
	fmt.Println(restult)
}*/

//q3 creating order 
/*package main
import (
	"errors"
	"fmt"
)
func createOrder(quantity int)(string, error){
	if quantity <= 0 {
		return"", errors.New("quantity must be greater than 0")
	}else if
	quantity > 10 {
		return"", errors.New("maximum order quantity is 10")
	}
	return"order created sucessfullyy", nil
}
func main(){
	result, err:=  createOrder(15)
	if err!= nil {
		fmt.Println("order failed ", err)
	}
	fmt.Println(result)
}
output 
PS C:\golang\error_handler> go run .\errorhandeling.go
order created sucessfullyy
PS C:\golang\error_handler> go run .\errorhandeling.go
order failed  maximum order quantity is 10
*/


//q5: payment validation
/*package main
import (
	"errors"
	"fmt"
)
func processPayment(amount int, balance int) error{
	if amount <= 0{
		return errors.New("invalid oayment amount")
	}else if amount > balance {
		return errors.New("insufficient balance")
	}
	return nil
}
func main() {
	err := processPayment(1200, 100)
	if err != nil{
		fmt.Println("payment failed", err)
	}
}*/



// package main
// import(
// 	"errors"
// 	"fmt"
// )
// func processPayment(amount int, balance int) error{
// 	if amount
// }


//multiple return values and calculating a resturant bill

// it is the combinations of functions, conditions, calculations and errors

/* package main
import (
	"errors"
	"fmt"
)
func calculateBill(price int, quantity int )(int, error){
	if price <= 0 {
		return 0, errors.New("invalid price")
	} else if quantity <=0 {
		return 0, errors.New("invalid quantity")
	} 
	return price*quantity, nil
}
func main() {
	total, err := calculateBill(200, 5)
	if err != nil{
		fmt.Println("bill calculation failed", err)
	}
	fmt.Println("total bill", total)
} */
//PS C:\golang\error_handler> go run .\errorhandeling.go
//total bill 1000



// q7: inventory management(go error handeling)

/*package main
import(
	"errors"
	"fmt"
)
func updateStock(currentStock int, orderQuantity int)(int, error){
	if orderQuantity <= 0{
		return 0, errors.New("invalid quantity")
	}else if orderQuantity > currentStock{
		return 0, errors.New("not enough stock")
	}
	return currentStock - orderQuantity, nil
}
func main() {
	remaining, err := updateStock(20, 25)
	if err != nil {
		fmt.Println("stock update failed", err)
	}
	fmt.Println("remaining stock: ", remaining)
}
	*/


//q8: payment processing practical backend 
/*package main
import (
	"errors"
	"fmt"
) 
func processPayment(amount int, balance int) error {
	if amount <= 0 {
		return errors.New("invalid payment method")
	}else if amount > balance {
		return errors.New("insufficient balance")
	} 
	return nil
}
func main(){
	 err := processPayment(1500, 1000)
	if err != nil {
		fmt.Println("payment failed: ",err)
		return
	}
	fmt.Println("payment succesfull")
}*/

//q9: error wrapping go(backend development)
package main
import (
	"errors"
	"fmt"
)
 var ErrInsufficientBalance = errors.New("insufficinet balance")
func withdraw(amount int, balance int) error {
	if amount <= 0 {
		return errors.New("invalid withdrawal amount")
	}else if amount>balance{
		return fmt.Errorf("withdrawal failed: %w", ErrInsufficientBalance)
	}
	return nil
}
func main () {
	err := withdraw(1500,1800)
	if err != nil {
		fmt.Println("amount insufficient", err)
		return
	}
	fmt.Println("success")
}