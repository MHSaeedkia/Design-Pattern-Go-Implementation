package main

import "fmt"

type Burger struct {
	size      int
	cheese    bool
	pepperoni bool
	lettuce   bool
	tomato    bool
}

func NewBurger(burgerBuilder *BurgerBuilder) *Burger {
	return &Burger{
		burgerBuilder.Size,
		burgerBuilder.Cheese,
		burgerBuilder.Pepperoni,
		burgerBuilder.Lettuce,
		burgerBuilder.Tomato,
	}
}

func (b *Burger) getDescription() string {
	return fmt.Sprintf("This is a %v inch burger", b.size)
}

type BurgerBuilder struct {
	Size      int
	Cheese    bool
	Pepperoni bool
	Lettuce   bool
	Tomato    bool
}

func NewBurgerBuilder() *BurgerBuilder {
	return &BurgerBuilder{}
}

func (b *BurgerBuilder) addSize(size int) *BurgerBuilder {
	b.Size = size
	return b
}

func (b *BurgerBuilder) addCheese(cheese bool) *BurgerBuilder {
	b.Cheese = cheese
	return b
}

func (b *BurgerBuilder) addPepperoni(pepperoni bool) *BurgerBuilder {
	b.Pepperoni = pepperoni
	return b
}

func (b *BurgerBuilder) addLettuce(lettuce bool) *BurgerBuilder {
	b.Lettuce = lettuce
	return b
}

func (b *BurgerBuilder) addTomato(tomato bool) *BurgerBuilder {
	b.Tomato = tomato
	return b
}

func (b *BurgerBuilder) Build() *Burger {
	return NewBurger(b)
}

func main() {
	fmt.Println("Hello Builder Pattern")

	burger := NewBurgerBuilder().
		addSize(10).
		addTomato(true).
		addLettuce(false).
		addCheese(true).
		addPepperoni(true).
		Build()

	fmt.Println("burger description: ", burger.getDescription())
}
