package main

import (
	"fmt"
	"strings"
)

const PASSWORD = "1234"

type Door interface {
	Open()
	Close()
}

type LabDoor struct{}

func (ld *LabDoor) Open() {
	fmt.Println("Opening lab door")
}

func (ld *LabDoor) Close() {
	fmt.Println("Closing lab door")
}

type SecuredDoor struct {
	door Door
}

func NewSecureDoor(door Door) *SecuredDoor {
	if door == nil {
		panic("door can not be nil")
	}
	return &SecuredDoor{door}
}

func (sd *SecuredDoor) Open(password string) {
	if authenticate(password) {
		sd.door.Open()
	} else {
		fmt.Println("Big no! It ain't possible")
	}
}

func authenticate(password string) bool {
	return strings.EqualFold(password, PASSWORD)
}

func (sd *SecuredDoor) Close() {
	sd.door.Close()
}

func main() {
	fmt.Println("Hello Proxy Pattern")

	door := NewSecureDoor(&LabDoor{})
	door.Open("invalid") // Big no! It ain't possible.

	door.Open("1234") // Opening lab door
	door.Close()      // Closing lab door
}
