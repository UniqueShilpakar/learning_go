/*Function declaration and calling
package main 
import "fmt"

func greet() {
	fmt.Println("hello")
}
func main(){
	greet()
}*/

//functions with parameters

/*package main
import "fmt"

func greet(name string){
	fmt.Println("hello", name)
}
func main() {
	greet("uni")
	greet("ram")
}*/

//multiple parameters

// package main
// import "fmt"

//  func add(a int , b int){
// 	fmt.Println(a+b)
//  } 
//  func main() {
// 	add(2, 2)
//  }

/*package main
import "fmt"

func min(a int, b int){
	fmt.Println(a - b)
}
func main() {
	min(56,66)
}*/


//multiple retuurn values
/*package main
import "fmt" 
func calculate(a, b int)(int, int){
	sum := a +b
	difference := a-b

	return sum, difference
}
func main(){
	sum, difference:= calculate(20,10)

	fmt.Println("sum: ", sum)
	fmt.Println("difference: ", difference)
}

*/

//combining the practical example with restirant management system

/*package main
import "fmt"

func calculateTotal(price , quantity int) int{
	return price * quantity
}
 func applyDiscount(total, discount int) int {
	return total - discount
 }

 func main() {
	momoTotal := calculateTotal(150,2)
	finaltotal := applyDiscount(momoTotal, 20)

	fmt.Println("momoTotal: ", momoTotal)
	fmt.Println("final total: ", finaltotal)

 }*/

 //Write a function square() that accepts an integer and returns its square.

 /*package main
 import "fmt"

 func square(a int) int {
	return  a * a
 }
 func main() {
	//fmt.Println("the value of square: ",result)
	result:= square(2)
	fmt.Println("the return value is: ", result)
 }
*/

//odd even

/*package main
import "fmt"

func oddeven(a int) bool {
	if a % 2 == 0{
		return true
	}else{
		return false
	}
}
func main() {
	result:= oddeven(9)
	fmt.Println("this number is even ?", result)
}*/