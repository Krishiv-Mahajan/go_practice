package main

import "fmt"
func main() {
	age := 4

	switch age{
	case 18:
		fmt.Print("Not Adult")
	case 4:
		fmt.Print("Child")
	default:
		fmt.Print("Adult")
	}

	//no need for break in this


	//multiple cases
	switch age{
	case 0,1,2,3,4,5,6,7,8,9:
		fmt.Print("Child")
	default:
		fmt.Print("Adult")
	}

	//type switch
	whoami := func(i interface{}){
		switch l := range i.(type){
		case int:
			fmt.Printf("I am an int %d\n", l)
		case string:
			fmt.Printf("I am a string %s\n", l)
		default:
			fmt.Printf("I am of type %T\n", l)
		}
	}
}