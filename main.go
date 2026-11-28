package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {

	var ourOTP int
	// rand.IntN gives between 0 and 8999, adding 1000 shifts the range to [1000,9999]
	ourOTP = rand.IntN(9000) + 1000
	fmt.Println("our OTP is", ourOTP)

	var cnt int

	for range 10000 {
		temp := rand.IntN(9000) + 1000
		if ourOTP == temp {
			cnt++
		}
	}

	fmt.Println("number of times matched", cnt)
}
