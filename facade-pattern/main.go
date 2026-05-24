package main

import (
	"fmt"
	"time"
)

type Computer struct{}

func (c *Computer) GetElectricShock() {
	fmt.Println("Ouch!")
}

func (c *Computer) MakeSound() {
	fmt.Println("Beep beep!")
}

func (c *Computer) ShowLoadingScreen() {
	fmt.Println("Loading..")
}

func (c *Computer) Bam() {
	fmt.Println("Ready to be used!")
}

func (c *Computer) CloseEverything() {
	fmt.Println("Bup bup bup buzzzz!")
}

func (c *Computer) Sooth() {
	fmt.Println("Zzzzz")
}

func (c *Computer) PullCurrent() {
	fmt.Println("Haaah!")
}

type ComputerFacade struct {
	computer *Computer
}

func NewComputerFacade(computer *Computer) *ComputerFacade {
	if computer == nil {
		panic("computer object is nil")
	}

	return &ComputerFacade{computer}
}

func (cf *ComputerFacade) TurnOn() {
	fmt.Println("---- Turn Computer On ----")
	cf.computer.GetElectricShock()
	cf.computer.MakeSound()
	cf.computer.ShowLoadingScreen()
	cf.computer.Bam()

}

func (cf *ComputerFacade) TurnOff() {
	fmt.Println("---- Turn Computer Off ----")
	cf.computer.CloseEverything()
	cf.computer.PullCurrent()
	cf.computer.Sooth()
}

func main() {
	fmt.Println("Hello Facade Pattern")

	computer := &Computer{}
	cf := NewComputerFacade(computer)
	cf.TurnOn()
	time.Sleep(time.Second * 2)
	cf.TurnOff()
}
