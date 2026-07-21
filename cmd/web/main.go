package main

import (
	"fmt"
)

func main() {
	var n int = 5

	for i := 1; i <= n; i++ {
		for j := 1; j <= n; j++ {

			if i == 1 || j == 1 || j == 5 || i == 5 {
				fmt.Print("*")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println(" ")
	}
	fmt.Println("================")
	var i int
	for i = 1; i <= 5; i++ {
		for j := 5; j >= 1; j-- {
			if i > j {
				fmt.Print("&")
			}

		}
		fmt.Println()
	}
	fmt.Println("==============")
	for i = 1; i <= 5; i++ {
		for j := 5; j >= 1; j-- {
			if i < j {
				fmt.Print("&")
			}

		}
		fmt.Println()
	}

	fmt.Println("=============")
	var repeater int = 5
	for a := 1; a <= repeater; a++ {
		for s := 1; s <= repeater-a; s++ {
			fmt.Print("-")
		}
		for b := 1; b <= a*2-1; b++ {
			fmt.Print("*")
		}
		fmt.Println("")
	}

	for i := repeater; i >= 1; i-- {
		for s := 1; s <= repeater-i; s++ {
			fmt.Print("-")
		}
		for b := 1; b <= 2*i-1; b++ {
			fmt.Print("#")
		}
		fmt.Println()
	}

	fmt.Println("=================================")
	var jmlBintang int = 5
	for b := 1; b <= jmlBintang; b++ {
		for s1 := 1; s1 <= jmlBintang-1; s1++ {
			fmt.Print(" ")
		}
		for as := 1; as <= jmlBintang+i; as++ {
			fmt.Print("*")
		}

		fmt.Println("")

	}

	/*
	   0000000000
	   0000000000
	    00000000
	     000000
	    00000000
	   0000000000
	   0000000000
	*/

	fmt.Println("========#=========")
	for i := 0; i <= 6; i++ {
		var rowsMid int = 4
		var space int = 0
		var stLeng int = 10
		if i == 2 {
			space = 1
		} else if i == rowsMid-1 {
			space = 2
		} else if i > rowsMid-1 && i < 5 {
			space = 1
		}

		if space > 0 {
			stLeng = stLeng - (space + space)
		}

		for s := 1; s <= space; s++ {
			fmt.Print(" ")
		}

		for a := 1; a <= stLeng; a++ {
			fmt.Print("8")
		}
		fmt.Println("")
	}
	/*
	 000000   000000
	  000000 000000
	   0000000000
	    00000000
	     000000
	    00000000
	   0000000000
	  000000 000000
	 00000    000000
	*/

}
