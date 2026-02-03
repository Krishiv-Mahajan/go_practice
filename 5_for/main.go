package main

import "fmt"

//for is the only construct for loop in go
func main(){
	//while loop
	i:=1
	for i<=3{
		fmt.Print(i)
		i++
	}
	
	/*infinite loop
	for{
		fmt.Print(1)
	}*/

	//clasic for loop
	for j:=1;j<=3;j++{
		fmt.Print(j)
	}

	//break and continue also work

	//range
	for l:= range 10{//3 excluded
		fmt.Print(l)
	}
}

