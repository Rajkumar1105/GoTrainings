package main

import (
	"fmt"
)
func main() {
fmt.Println("Vowels Counter")
mahesh:="mahesh"
fmt.Println(mahesh)
// something:=len(mahesh)
// fmt.Println(something)
fmt.Println("Grid coordinates:")
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf("  (%d,%d) ", i, j)
		}
		fmt.Println()
	}
	fmt.Println()
	an:=EvenOdd(45)
	fmt.Println(an)
	fmt.Println(isLargestOfThree(1,23,3))
	fmt.Println(isEligibleToVote(24))
	fmt.Println(gradeCalc(89))
	fmt.Println(isUser("admi6",1235))
	fmt.Println(isLeapYear(2004))
	fmt.Println(discount(4000))
	fmt.Println(sumAll(1,2,3,4,5,6,7,8))
	fmt.Println(aad(2,3))
	result:=func(v,b int)int{
		return v*b
	}(5,5)
	fmt.Println(result)
	
}
//conditionals
func EvenOdd(a int)string{
	if a%2==0{
		return "Even"
	}else{
		return "odd"
	}
}
func isLargestOfThree(i,j,k int)string{
	if i>j && i>k{
		return "I is greter"
	}else if j>k && j >i{
		return "j is  greater"
	}else{
		return "k is greater"
	}
}
func isEligibleToVote(age int)string{
	if age>=18{
		return "eligible to vote"
	}else{
		return "Not eeligible to vote"
	}
}
func gradeCalc(marks int)string{
	if marks>=90{
		return "A"
	}else if marks>=75 && marks<90{
		return "B"
	}else if marks>=50 && marks<75{
		return "C"
	}else{
		return "Fail"
	}
}
func isUser(username string ,password int)string{
	if username=="admin"{
		if password==123{
			return "You are login is Succesful"
		}else{
			return "Incorrect password"
		}
	}else{
		return "Invalid Username"
	}
}
func isLeapYear(year int)bool{
	if (year%4==0 && year%100!=0)||year%400==0{
		return true
	}else{
		return false
	}
}
func discount(amt float32)float32{
	if amt>5000{
		amt=amt*0.2
		return amt
	}else if amt>2000{
		amt=amt*0.1
		return amt
	}else{
		return amt
	}
}
// func isPrime(nu int)string{

// }

func sumAll(numbs ...int)int{
	totals:=0
	for _,num:=range numbs{
		totals=totals+num
	}
	return totals
}


func aad(e ,f int)int{
	return e+f
}
