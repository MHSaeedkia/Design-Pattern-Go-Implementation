package main

// --------------- Simple Factory ---------------
type Door interface {
	getWidth() int
	getHeight() int
}

type WoodenDoor struct {
	width  int
	height int
}

func NewWoodenDoor(width, height int) *WoodenDoor {
	return &WoodenDoor{width, height}
}

func (wd *WoodenDoor) getWidth() int {
	return wd.width
}

func (wd *WoodenDoor) getHeight() int {
	return wd.height
}

type DoorFactory struct{}

func (df *DoorFactory) makeDoor(width, height int) Door {
	return NewWoodenDoor(width, height)
}
