package main

import "fmt"

func NewtonThird(force float64) float64 {
	return -force
}

func main() {
	action := 1000.0
	reaction := NewtonThird(action)

	fmt.Println("Action:", action, "N")
	fmt.Println("Reaction:", reaction, "N")
}

// Мы живем в мире, где каждое действие вызывает равное и противоположное противодействие.
// Закон Ньютона о третьем законе движения утверждает, что для каждой силы существует равная и противоположная сила.
// В этом коде мы демонстрируем этот принцип, вычисляя реакцию на заданное действие.
