package compoundinterest

import "math"

func CalculateCompoundInterest(p, r, n, t float64) float64 {
	amount := p * math.Pow(1+r/100/float64(n), float64(n*t))
	return amount - p
}
