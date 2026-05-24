package main

import "fmt"

type KaraTea struct{}

type TeaMaker struct {
	availableTea map[string]KaraTea
}

func NewTeaMaker() *TeaMaker {
	return &TeaMaker{make(map[string]KaraTea)}
}

func (tm *TeaMaker) Make(preference string) KaraTea {
	karaTea, ok := tm.availableTea[preference]
	if !ok {
		karaTea = KaraTea{}
		tm.availableTea[preference] = karaTea
	}

	return karaTea
}

type TeaShop struct {
	teaMaker *TeaMaker
	orders   map[int]KaraTea
}

func NewTeaShop(teaMaker *TeaMaker) *TeaShop {
	return &TeaShop{teaMaker, make(map[int]KaraTea)}
}

func (ts *TeaShop) TakeOrder(teaType string, table int) {
	ts.orders[table] = ts.teaMaker.Make(teaType)
}

func (ts *TeaShop) Serve() {
	for tableNum := range ts.orders {
		fmt.Printf("Serving Tea to table %v\n", tableNum)
	}
}

func main() {
	fmt.Println("Hello Flyweight Pattern")

	teaMaker := NewTeaMaker()
	teaShop := NewTeaShop(teaMaker)

	teaShop.TakeOrder("less sugar", 1)
	teaShop.TakeOrder("more milk", 2)
	teaShop.TakeOrder("without sugar", 5)

	teaShop.Serve()
}
