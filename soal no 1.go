package main

import (
	"fmt"
	"math/big"
)

// factorial menghitung n! menggunakan big.Int
func factorial(n int64) *big.Int {
	result := big.NewInt(1)
	for i := int64(2); i <= n; i++ {
		result.Mul(result, big.NewInt(i))
	}
	return result
}

// computeFraction menghitung (n!) / (2^n) dengan pembulatan ke atas
func computeFraction(n int64) *big.Int {
	// Hitung n!
	num := factorial(n)

	// Hitung 2^n
	den := new(big.Int).Exp(big.NewInt(2), big.NewInt(n), nil)

	// Hasil bagi dan sisa
	quotient := new(big.Int)
	remainder := new(big.Int)

	quotient.DivMod(num, den, remainder)

	// Jika ada sisa, tambahkan 1 (ceil)
	if remainder.Cmp(big.NewInt(0)) > 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	return quotient
}

func main() {
	var n int64 = 10
	result := computeFraction(n)
	fmt.Printf("Hasil ceil(%d! / 2^%d) = %s\n", n, n, result.String())
}
