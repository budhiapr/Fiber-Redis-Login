package main

import (
	"fmt"
	"math"
	"math/big"
)

// Menghitung faktorial bilangan bulat non-negatif n.
func factorial(n int64) *big.Int {
	result := big.NewInt(1)
	for i := int64(2); i <= n; i++ {
		result.Mul(result, big.NewInt(i))
	}
	return result
}

// menghitung (n! / 2^n), mwmbulatkan hasilnya ke atas
func f(n int64) int64 {
	factN := factorial(n)
	pow2N := big.NewInt(1)
	pow2N.Lsh(pow2N, uint(n))

	numerator := new(big.Rat).SetInt(factN)
	denominator := new(big.Rat).SetInt(pow2N)
	divisionResult := new(big.Rat).Quo(numerator, denominator)

	floatResult, _ := divisionResult.Float64()

	return int64(math.Ceil(floatResult))
}

func main() {
	n := int64(5)
	result := f(n)
	fmt.Printf("f(%d) = %d\n", n, result)

	n2 := int64(10)
	result2 := f(n2)
	fmt.Printf("f(%d) = %d\n", n2, result2)
}
