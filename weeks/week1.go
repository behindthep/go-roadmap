package weeks

import "fmt"

func miniCalculator() {
	var firstNum, secondNum float64

	fmt.Println("Write down two numbers:")
	// type not a pointer: int
	// В Go все аргументы передаются в функции по значению (копируются).
	// Если передать в fmt.Scan переменную, функция получит её локальную копию. запишет считанные данные в копию, но исходная переменная останется без изменений.
	// Передача указателя (&переменная) даёт функции доступ к ячейке памяти переменной.
	_, err := fmt.Scan(&firstNum, &secondNum)

	if err != nil {
		fmt.Println("Write only numbers:", err)
	} else {
		fmt.Println(firstNum + secondNum)
	}
}

func isEvenOrOdd() {
	var number int

	fmt.Println("Write down the number and find out it's even or odd:")
	_, err := fmt.Scan(&number)

	// if - ветвление логики программы
	if err != nil {
		fmt.Println("Write only number type:", err)
	} else {
		if isEven(number) {
			fmt.Println(number, " is Even.")
		} else {
			fmt.Println(number, " is Odd.")
		}
	}
}

func isEven(number int) bool {
	if number%2 == 0 {
		return true
	}
	return false
}

func printMultiplicationTableFrom1To10() {
	for i := 1; i <= 10; i++ {
		for j := 1; j <= 10; j++ {
			// formated print
			fmt.Printf("%d * %d = %d\n", i, j, i*j)
		}
	}
}
