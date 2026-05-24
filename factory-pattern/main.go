package main

import "fmt"

func main() {
	fmt.Println("Hello Factory Pattern")

	// --------------- Simple Factory ---------------
	doorFactory := &DoorFactory{}
	door := doorFactory.makeDoor(10, 11)
	fmt.Printf("door width: %v\n", door.getWidth())
	fmt.Printf("door height: %v\n", door.getHeight())

	// --------------- Factory Method ---------------
	devManager := NewDevelopmentManager()
	devManager.TakeInterview()

	marketManager := NewMarketingManager()
	marketManager.TakeInterview()

	// --------------- Abstract Factory ---------------
	woodenDoorFactory := NewWoodenDoorFactory()
	wDoor := woodenDoorFactory.makeDoor()
	wExpert := woodenDoorFactory.makeFittingExpert()
	wDoor.getDescription()
	wExpert.getDescription()

	ironDoorFactory := NewIronDoorFactory()
	iDoor := ironDoorFactory.makeDoor()
	iExpert := ironDoorFactory.makeFittingExpert()
	iDoor.getDescription()
	iExpert.getDescription()
}
