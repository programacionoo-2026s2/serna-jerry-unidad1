package main

import "fmt"

func main() {
	for i := 1; i <= 24; i++ {
		switch {
		case i%12 == 0:
			fmt.Print("Fallo ")
		case i%4 == 0:
			fmt.Print("Aviso ")
		case i%6 == 0:
			fmt.Print("Check ")
		default:
			fmt.Print(i, " ")
		}
	}
}
