package main

import "fmt"

func main(){
	age:=4
	if age>18{
		fmt.Print("Adult")
	} else if age==18{
		fmt.Print("Not Adult")
	}else {
		fmt.Print("Child")
	}

	//can declare variable in if condition	
	if age:=4; age<18{
		fmt.Print("Child")
	} else {
		fmt.Print("Adult")
	}
	// no ternary operator in go

}
