// package main
// import "fmt"
// type products struct{
// 	Name string
// 	price int
// }
// func main() {
// 	momo:= products{
// 		Name: "momo",
// 		price: 200,
// 	}
// 	fmt.Println(momo)
// }

//creating multiple products

/*
package main
import "fmt"
type products struct{
	Name string
	Price int
}
func main() {
	momo:= products{Name: "momo", Price: 120}
	suncream:= products{Name: "areo", Price: 1250}
	fmt.Println(momo.Name, momo.Price)
	fmt.Println(suncream.Name, suncream.Price)
}
	*/

	//structure with a function
	/*package main
	import "fmt"

	type Product struct{
		Name string
		Price int
		cousine string 
	}
	func claculateTotal(product Product, quantity int) int {
		return product.Price * quantity
	}

	func main() {
		momo:= Product{Name : "momo", Price: 120, cousine: "steam momo" }
		total:= claculateTotal(momo, 5)

		fmt.Println("Product: ", momo.Name)
		fmt.Println("Total: ", total)
		fmt.Println("cousine: ", momo.cousine)
	}*/

	/*package main
	import "fmt"

	type student struct{
		Name string
		Course string
		Age int
	}
	func main() {
		student1:= student{
			Name: "uniquee", Course: "BCA", Age: 23,
		}
		student2:= student{
			Name: "Ram", Course: "Python", Age: 24,
		}

		fmt.Println("Student: ", student1.Name)
		fmt.Println("Course: ", student1.Course)
		student1.Age= 22
		fmt.Println("updared age: ",student1.Age)

		fmt.Println("Name: ", student2.Name)
		fmt.Println("course: ", student2.Course)
		fmt.Println("age: ",student2.Age)
	}*/

	/*Output
Student:  uniquee
Course:  BCA
updared age:  22
Name:  Ram
course:  Python
age:  24*/
	

//Methods
//--------------------------------------
/*
func associated with a partuicular type
for eg, instead of passing to a normal functions, we can attach a
method directlt to the student struct*/

/*normal func
func displayStudent(s student){
	fmt.println(s.Name)
}
method
	func (s student) displayStudent{
		fmt.println(s.Name)
	}
*/
	//example 
/*package main
import "fmt"

type student struct{
	Name string
	Age int
}

func (s student) displayStudent(){
	fmt.Println("name: ", s.Name)
	fmt.Println("Age: ", s.Age)
}
func main() {
	student1:= student{
		Name: "uniq",Age: 24,
	}
	student1.displayStudent()
}

Output
PS C:\golang\structure> go run .\struct.go
name:  uniq
Age:  24*/

/*ombining pointers with struct methods.

Suppose i want to increase a student's age.*/

/*package main
import "fmt"
 type student struct {
	Name string
	Age int
 }
 func (s *student) increaseAge(){
	s.Age++
 }
 func main() {
	student1:= student{
		Name: "Uni", Age: 21,
	}
	student1.increaseAge()
	fmt.Println(student1.Age)
 }*/

/* //practice challange 
package main
 import "fmt"

 type Product struct{
	Name string
	Price int
	Quantity int
 }
 func (p Product) displayProduct() {
	fmt.Println("Name: ", p.Name)
	fmt.Println("Price: ", p.Price)
	fmt.Println("Quantity: ", p.Quantity)
 }
 func (p *Product) updatePrice(newPrice int){
	p.Price = newPrice
 }

 func main() {
	Product1:= Product{
		Name: "icecream", Price: 80,Quantity: 5,
	}
	Product1.displayProduct()
	Product1.updatePrice(90)

	fmt.Println("\n After updating price: ")
	Product1.displayProduct()
 }*/


 //nested structs and struct compositions 
 //-------------------------------------------------
 /*nested struct means a struct is used as a field inside another struct
 for eg
 order id
 customer info
 quantity

 instead of keeping everything seperate, we organize it using nested structs*/

 //eg

 /*package main
 import "fmt"

 type Customer struct{
	Name string
	Phone int
 }

 type Product struct{
	Name string
	Price int
 }

 type Order struct{
	OrderId int
	Customer Customer
	Product Product
	Quantity int
 }
 func main() {
	Order1 := Order{
		OrderId: 101,
		Customer: Customer{
			Name: "uniq", Phone: 9761626772,
		},
		Product: Product{
			Name: "sunscreem",
			Price: 1200,
		},
		Quantity: 5,
	}
	fmt.Println("order :",Order1.OrderId)
	fmt.Println("customer:", Order1.Customer.Name)
	fmt.Println("phone:",Order1.Customer.Phone)
	
	fmt.Println("product:",Order1.Product.Name)
	fmt.Println("product price:",Order1.Product.Price)
	fmt.Println("quantity:",Order1.Quantity)


 }*/