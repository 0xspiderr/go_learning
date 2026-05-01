package main

import "fmt"
import "math"

func Sqrt(x float64) float64 {
	z := 1.0
	for i := 0; i < 10; i++ {
		if z == (z*z-x)/(2*z) {
			return z
		}
		z -= (z*z - x) / (2 * z)
		fmt.Println(z)
	}
	return z
}

func main() {
	Sqrt(2)
	fmt.Println(math.Sqrt(2))
}
