/*package main 
import "fmt"
func main(){
	orderstatus:= "pending"
	fmt.Println(orderstatus)
}*/

// What is a pointer?
// A pointer is a variable that stores the memory address of another variable, rather than directly storing its value.

// Think of it this way:
// - Variable = Your house.
// - Value = What's inside your house.
// - Pointer = Your house address.
// In Go, we use two important operators:
// Operator	Meaning
// &	Gets the memory address of a variable
// *	Accesses the value stored at that address

//& and address operators
/*package main
import "fmt"
func main() {
	orderstatus := "pending"
	fmt.Println(orderstatus)
	fmt.Println(&orderstatus)
}*/

// output 
// 	pending
// 	0x3a9f35d1c070 gives you the memory address of the variable.

//unerstanding *(dereference operators)

/*package main
import "fmt"
 
func main(){
	orderstatus:= "pending"
	var statusPointer *string
	statusPointer = &orderstatus
	fmt.Println("orginal value:", orderstatus)
	fmt.Println("memory adderee:", statusPointer)
	fmt.Println("value through pointer:", *statusPointer)
}*/

//CHANGING the original value using pointer 
/*package main
import "fmt"
func main () {
	orderStatus:="pending"
	statusPointer:= &orderStatus
	*statusPointer = "completed"
	fmt.Println(orderStatus)
}
output completed*/

//part 2 of go pointer nil pointers and pointer safety

//nil pointer vanekoo yesto pointer ho jasle chai nil value vayeko memory
//any memory location point gardaina  

//for eg
// package main
// import "fmt"
// func main() {
// 	var p *int
// 	fmt.Println(p)
// }

//to  check nil pointer
package main
	import  "fmt"
	func main(){
		var p *int
		if p != nil{
			fmt.Println(*p)
		}else{
			fmt.Println("pointer is null")
		}
	}
