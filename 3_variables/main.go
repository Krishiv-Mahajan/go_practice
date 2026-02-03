package main

import "fmt"

func main(){
	var name string="krishu"//option one
	var age=22 //option two, type inferred
	//var isadult bool=true
	friendCount:=5 //option three,shorthand declaration
	
	
	
	//once decleared,needs to be used else error
	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(friendCount)



	//jab value baad me assign karni ho toh option one hi use karni hogi
	// := only used inside the function
	
}
