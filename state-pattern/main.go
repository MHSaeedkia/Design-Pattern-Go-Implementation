package main

import (
	"fmt"
	"strings"
)

type WritingState interface {
	Write(words string)
}

type UpperCase struct{}

func (uc *UpperCase) Write(words string) {
	fmt.Println(strings.ToUpper(words))
}

type LowerCase struct{}

func (uc *LowerCase) Write(words string) {
	fmt.Println(strings.ToLower(words))
}

type DefaultText struct{}

func (uc *DefaultText) Write(words string) {
	fmt.Println(words)
}

type TextEditor struct {
	state WritingState
}

func NewTextEditor(state WritingState) *TextEditor {
	return &TextEditor{state}
}

func (te *TextEditor) SetState(state WritingState) {
	te.state = state
}

func (te *TextEditor) Type(words string) {
	te.state.Write(words)
}

func main() {
	fmt.Println("Hello State Pattern")

	editor := NewTextEditor(&DefaultText{})

	editor.Type("First line")

	editor.SetState(&UpperCase{})
	editor.Type("Second line")
	editor.Type("Third line")

	editor.SetState(&LowerCase{})
	editor.Type("Fourth line")
	editor.Type("FIFTH line")
}
