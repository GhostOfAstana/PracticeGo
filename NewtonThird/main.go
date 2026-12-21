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

// Макромир Ньютоновской физики: Взаимодействие тел и силы, действующие друг на друга, создают равные и противоположные реакции.
// В данном примере функция NewtonThird принимает силу (action) и возвращает противоположную силу (reaction), демонстрируя третий закон Ньютона.
// В реальной физике, если один объект оказывает силу на другой, второй объект оказывает равную по величине и противоположную по направлению силу на первый объект.
