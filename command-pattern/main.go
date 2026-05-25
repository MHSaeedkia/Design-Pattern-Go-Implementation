package main

import "fmt"

type Bulb struct{}

func (b *Bulb) TurnOn() {
	fmt.Println("Bulb is turned ON")
}

func (b *Bulb) TurnOff() {
	fmt.Println("Bulb is turned OFF")
}

type Command interface {
	Execute()
	Undo()
	Redo()
}

type TurnOn struct {
	bulb Bulb
}

func (t *TurnOn) Execute() {
	t.bulb.TurnOn()
}

func (t *TurnOn) Undo() {
	t.bulb.TurnOff()
}

func (t *TurnOn) Redo() {
	t.Execute()
}

type TurnOff struct {
	bulb Bulb
}

func (t *TurnOff) Execute() {
	t.bulb.TurnOff()
}

func (t *TurnOff) Undo() {
	t.bulb.TurnOn()
}

func (t *TurnOff) Redo() {
	t.Execute()
}

type RemoteControl struct{}

func (rc *RemoteControl) Submit(command Command) {
	command.Execute()
}

func main() {
	fmt.Println("Hello Command Pattern")

	bulb := Bulb{}
	turnOnCmd := &TurnOn{bulb}
	turnOffCmd := &TurnOff{bulb}

	remoteControl := RemoteControl{}
	remoteControl.Submit(turnOnCmd)
	remoteControl.Submit(turnOffCmd)
}
