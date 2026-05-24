package main

import "fmt"

type Lion interface {
	roar()
}

type AfricanLion struct{}

func (a *AfricanLion) roar() {
	fmt.Println("African Lino roaring")
}

type AsianLion struct{}

func (a *AsianLion) roar() {
	fmt.Println("Asian Lino roaring")
}

type Hunter struct{}

func (h *Hunter) Hunt(lion Lion) {
	fmt.Println("Attacking and listening...🦻")
	lion.roar()
}

type WildDog struct{}

func (w *WildDog) bark() {
	fmt.Println("wild dog barking")
}

type WildDogAdapter struct {
	wildDog *WildDog
}

func NewWildDogAdapter(wildDog *WildDog) Lion {
	return &WildDogAdapter{wildDog}
}

func (wd *WildDogAdapter) roar() {
	wd.wildDog.bark()
}

func main() {
	fmt.Println("Hello Adapter Pattern")

	wildDog := &WildDog{}
	wildDogAdapter := NewWildDogAdapter(wildDog)
	hunter := Hunter{}
	hunter.Hunt(wildDogAdapter)
}
