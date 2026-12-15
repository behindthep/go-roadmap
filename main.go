// с пакета main начинается выполнение программы. любая исполняемая программа должна быть в пакете main
package main

// подключение встроеенного пакета (модуля. набор функций) для форматированного вывода в консоль
import (
	"fmt"
	// "go-roadmap/week1basics"
)

// func main() - точка входа в программу. go run main.go, main() выполняется первой
func main() {
	var (
		innerText   = "LL"
		temperature float64
	)
	var i int
	var i2 = 1243
	i3 := -387

	var name, age = "Tom", 27

	fmt.Println("Hello, Juliet...", i, i2, i3, innerText, temperature, name, age)

	// week1
	// miniCalculator()
	// isEvenOrOdd()
	// multiplicationTable()

	// week2
	// makeUser()
	// makeRectangle()

	// week3
	// removeDuplicatesFromSliceWithMap([]int{1, 2, 2, 3, 1, 4})
	// reverseSlice([]int{1, 2, 2, 4, 5, 6})
	// countSymbolFreqencyWithMap("hello world")
	// Subslice([]int{12, 2, 1, 2, 2, 4, 5, 6, 7}, 2, 6)

	// week4
	type Person struct {
		Name    string
		Surname string
		Age     int
	}
	var Jonh Person
	// Jonh := Person{}
	fmt.Println(Jonh)
}
