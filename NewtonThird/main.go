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

// Закон Ньютона о действии и противодействии гласит, что на каждое действие есть равное и противоположное противодействие.
// В данном коде функция NewtonThird принимает силу действия и возвращает противоположную силу реакции.
// В функции main задается сила действия, вызывается функция NewtonThird для получения силы реакции, и результаты выводятся на экран.
// The code demonstrates Newton's Third Law of Motion, which states that for every action, there is an equal and opposite reaction.
// The function NewtonThird takes an action force as input and returns the corresponding reaction force. In the main function, an action force is defined,
// the reaction force is calculated using the NewtonThird function, and both forces are printed to the console.
