package main

import "fmt"

func main() {
	a := 10
	b := 3
	c := 19

	fmt.Println(a + b - c)
	fmt.Println(a - b)
	fmt.Println(a * b)
	fmt.Println(a / b)
	fmt.Println(a % b)

	fmt.Println(a == b)
	fmt.Println(a != b)
	fmt.Println(a < b)

	a++
	fmt.Println(a)

	a--
	fmt.Println(a)

	nilai := 74
	hadir := true

	if nilai >= 75 && hadir {
		fmt.Println("KOWE LULUS BOS")
	} else {
		fmt.Println("DLOGOK NGONO E RA LULUS RA BECUS BLASS KOWE")
	}

}
