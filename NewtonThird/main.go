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

// Теория мощности Таэквон-До (Taekwondo Power Theory) утверждает, что сила удара в боевых искусствах, таких как тхэквондо,
// может быть значительно увеличена за счет правильного использования техники и механики тела.
// Согласно этой теории, сила удара зависит не только от физической силы бойца, но и от его способности эффективно передавать энергию через тело в момент удара.
