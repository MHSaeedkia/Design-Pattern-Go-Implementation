package main

import "fmt"

type Coffee interface {
	GetCost() int
	GetDescription() string
}

type SimpleCoffee struct{}

func NewSimpleCoffee() Coffee {
	return &SimpleCoffee{}
}

func (s *SimpleCoffee) GetCost() int {
	return 5
}

func (s *SimpleCoffee) GetDescription() string {
	return "Simple Coffee"
}

type MilkCoffee struct {
	coffee Coffee
}

func NewMilkCoffee(coffee Coffee) Coffee {
	return &MilkCoffee{coffee}
}

func (m *MilkCoffee) GetCost() int {
	return m.coffee.GetCost() + 1
}

func (m *MilkCoffee) GetDescription() string {
	return m.coffee.GetDescription() + ", Milk"
}

type WhipCoffee struct {
	coffee Coffee
}

func NewWhipCoffee(coffee Coffee) Coffee {
	return &WhipCoffee{coffee}
}

func (m *WhipCoffee) GetCost() int {
	return m.coffee.GetCost() + 1
}

func (m *WhipCoffee) GetDescription() string {
	return m.coffee.GetDescription() + ", Whip"
}

type VanillaCoffee struct {
	coffee Coffee
}

func NewVanillaCoffee(coffee Coffee) Coffee {
	return &VanillaCoffee{coffee}
}

func (m *VanillaCoffee) GetCost() int {
	return m.coffee.GetCost() + 1
}

func (m *VanillaCoffee) GetDescription() string {
	return m.coffee.GetDescription() + ", Vanilla"
}

func main() {
	fmt.Println("Hello Decorator Pattern")

	simpleCoffee := NewSimpleCoffee()
	fmt.Printf("describe: %s", simpleCoffee.GetDescription())
	fmt.Printf(" - $%v\n", simpleCoffee.GetCost())

	milkCoffee := NewMilkCoffee(simpleCoffee)
	fmt.Printf("describe: %s", milkCoffee.GetDescription())
	fmt.Printf(" - $%v\n", milkCoffee.GetCost())

	whipeCoffee := NewWhipCoffee(simpleCoffee)
	fmt.Printf("describe: %s", whipeCoffee.GetDescription())
	fmt.Printf(" - $%v\n", whipeCoffee.GetCost())

	vanillaCoffee := NewVanillaCoffee(simpleCoffee)
	fmt.Printf("describe: %s", vanillaCoffee.GetDescription())
	fmt.Printf(" - $%v\n", vanillaCoffee.GetCost())

	vanillaWhipeCoffe := NewVanillaCoffee(whipeCoffee)
	fmt.Printf("describe: %s", vanillaWhipeCoffe.GetDescription())
	fmt.Printf(" - $%v\n", vanillaWhipeCoffe.GetCost())

}
