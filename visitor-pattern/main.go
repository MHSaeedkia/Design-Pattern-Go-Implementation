package main

import "fmt"

type AnimalOperation interface {
	VisitMonkey(monkey *Monkey)
	VisitLion(lion *Lion)
	VisitDolphin(dolphin *Dolphin)
}

type Animal interface {
	Accept(operation AnimalOperation)
}

type Monkey struct{}

func (m *Monkey) Shot() {
	fmt.Println("Ooh oo aa aa")
}

func (m *Monkey) Accept(operation AnimalOperation) {
	operation.VisitMonkey(m)
}

type Lion struct{}

func (m *Lion) Roar() {
	fmt.Println("Roaaar")
}

func (m *Lion) Accept(operation AnimalOperation) {
	operation.VisitLion(m)
}

type Dolphin struct{}

func (m *Dolphin) Speak() {
	fmt.Println("Tuut tuttu tuutt")
}

func (m *Dolphin) Accept(operation AnimalOperation) {
	operation.VisitDolphin(m)
}

type Speak struct{}

func (s *Speak) VisitMonkey(monkey *Monkey) {
	monkey.Shot()
}

func (s *Speak) VisitLion(lion *Lion) {
	lion.Roar()
}

func (s *Speak) VisitDolphin(dolphin *Dolphin) {
	dolphin.Speak()
}

type Jump struct{}

func (s *Jump) VisitMonkey(monkey *Monkey) {
	fmt.Println("Jumped 20 feet high! on to the tree!")
}

func (s *Jump) VisitLion(lion *Lion) {
	fmt.Println("Jumped 7 feet! back on the ground!")
}

func (s *Jump) VisitDolphin(dolphin *Dolphin) {
	fmt.Println("Walked on water a little and disappeared")
}

func main() {
	fmt.Println("Hello Visitor Pattern")

	monkey := &Monkey{}
	lion := &Lion{}
	dolphin := &Dolphin{}

	speak := &Speak{}
	jump := &Jump{}

	monkey.Accept(speak)  // Ooh oo aa aa!
	lion.Accept(speak)    // Roaaar!
	dolphin.Accept(speak) // Tuut tutt tuttt!

	monkey.Accept(speak) // Ooh oo aa aa!
	monkey.Accept(jump)  // Jumped 20 feet high! on to the tree!

	lion.Accept(speak) // Roaaar!
	lion.Accept(jump)  // Jumped 7 feet! Back on the ground!

	dolphin.Accept(speak) // Tuut tutt tuutt!
	dolphin.Accept(jump)  // Walked on water a little and disappeared
}
