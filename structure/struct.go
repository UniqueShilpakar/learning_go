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
	