package main

import "fmt"

// --------------- Abstract Factory ---------------
type Dor interface {
	getDescription()
}

type WoodenDor struct{}

func NewWodenDor() Dor {
	return &WoodenDor{}
}

func (w *WoodenDor) getDescription() {
	fmt.Println("I'm a wooden door")
}

type IronDor struct{}

func NewIronDor() Dor {
	return &IronDor{}
}

func (i *IronDor) getDescription() {
	fmt.Println("I'm a iron door")
}

type DoorFittingExpert interface {
	getDescription()
}

type Welder struct{}

func NewWelder() DoorFittingExpert {
	return &Welder{}
}

func (w *Welder) getDescription() {
	fmt.Println("I can only fit iron doors")
}

type Carpenter struct{}

func NewCarpenter() DoorFittingExpert {
	return &Carpenter{}
}

func (c *Carpenter) getDescription() {
	fmt.Println("I can only fit wooden doors")
}

type DorFactory interface {
	makeDoor() Dor
	makeFittingExpert() DoorFittingExpert
}

type WoodenDoorFactory struct{}

func NewWoodenDoorFactory() DorFactory {
	return &WoodenDoorFactory{}
}

func (wf *WoodenDoorFactory) makeDoor() Dor {
	return NewWodenDor()
}

func (wf *WoodenDoorFactory) makeFittingExpert() DoorFittingExpert {
	return NewWelder()
}

type IronDoorFactory struct{}

func NewIronDoorFactory() DorFactory {
	return &WoodenDoorFactory{}
}

func (idf *IronDoorFactory) makeDoor() Dor {
	return NewWodenDor()
}

func (idf *IronDoorFactory) makeFittingExpert() DoorFittingExpert {
	return NewWelder()
}
