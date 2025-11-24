package main

import "fmt"

type Person struct {
	Name string
	Age  int
}

func log(message *Person) {
	fmt.Println(message.Name, message.Age)
	// fmt.Println(*&message.Name, *&message.Age)
}

func main() {

	var P1 Person = Person{
		Name: "Nuttaphon",
		Age:  21,
	}
	var pP1 *Person = &P1
	log(pP1)
}
