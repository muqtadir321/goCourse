package basics

import "fmt"

func main() {
	var age int
	var name = "John"
	count := 10
	lastName := "Doe"

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Count:", count)
	fmt.Println("Last Name:", lastName)

	// Defaullt values
	//Numeric types: 0
	//String: ""
	//Boolean: false
	//Pointer, slices, maps, channels, interfaces: nil

	// ....Scope of variables

}

func printName() {
	firstName := "Alice"
	fmt.Println("First Name:", firstName)
}
