package main

import "fmt"

type President struct{}

var instance *President

func GetInstance() *President {
	if instance == nil {
		instance = &President{}
	}
	return instance
}

func main() {
	fmt.Println("Hello Singleton Pattern")

	a := GetInstance()
	b := GetInstance()
	fmt.Println(a == b)
}
