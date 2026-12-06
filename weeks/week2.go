package weeks

import "fmt"

type User struct {
	Name, Email string
	Age         int
	Address     // Встроенное поле (только тип структуры без имени поля)
}

func makeUser() {
	antony := User{Name: "Antony", Age: 24, Email: "antony@antoty.antony", Address: Address{"Havana", "First"}}
	fmt.Printf("%+v\n", antony) // {Name:Antony Email:antony@antoty.antony Age:24}
	fmt.Println(antony.IsAdult())

	fmt.Printf("Name: %s, City: %s, Street: %s.", antony.Name, antony.City, antony.Street)
}

// Receiwer
func (user User) IsAdult() bool {
	if user.Age >= 18 {
		return true
	}
	return false
}

type Rectangle struct {
	Width, Height float64
}

func (rectangle Rectangle) Area() float64 {
	return rectangle.Width * rectangle.Height
}

func makeRectangle() {
	basicRectangle := Rectangle{4.5, 3}
	fmt.Printf("%+v\n", basicRectangle)
	fmt.Println(basicRectangle.Area())
}

// Composition
type Address struct {
	City, Street string
}
