package main

import "fmt"

func saxpy(a float32, x, y []float32) {
	y = y[:len(x)]
	for i, v := range x {
		y[i] = a*v + y[i]
	}
}

func main() {
	const n = 100000
	x, y := make([]float32, n), make([]float32, n)
	for i := range x {
		x[i] = float32(i%100) * 0.01
	}
	for r := 0; r < 20000; r++ {
		saxpy(0.001, x, y)
	}
	var sum float32
	for _, v := range y {
		sum += v
	}
	fmt.Printf("%g\n", sum)
}
