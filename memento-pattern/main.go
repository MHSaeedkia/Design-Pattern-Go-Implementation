package main

import "fmt"

type EditorMemento struct {
	content string
}

func NewEditorMemento(content string) *EditorMemento {
	return &EditorMemento{content}
}

func (em *EditorMemento) GetContent() string {
	return em.content
}

type Editor struct {
	content string
	memento *EditorMemento
}

func NewEditor() *Editor {
	return &Editor{"", &EditorMemento{}}
}

func (e *Editor) Type(word string) {
	e.content = e.content + " " + word
}

func (e *Editor) GetContent() string {
	return e.content
}

func (e *Editor) Save() {
	e.memento = NewEditorMemento(e.content)
}

func (e *Editor) Restore() {
	e.content = e.memento.GetContent()
}

func main() {
	fmt.Println("Hello Memento Pattern")

	editor := NewEditor()
	editor.Type("This is the first sentence.")
	editor.Type("This is second.")
	editor.Save()
	editor.Type("This is third.")
	fmt.Println(editor.GetContent())
	editor.Restore()
	fmt.Println(editor.GetContent())
}
