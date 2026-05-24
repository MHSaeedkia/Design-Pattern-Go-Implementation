package main

import "fmt"

type Robot struct {
	Name   string
	Skills []string
}

func (r *Robot) Clone() *Robot {
	newRobot := &Robot{
		Name: r.Name + " (Clone)",
	}

	newRobot.Skills = make([]string, len(r.Skills))
	copy(newRobot.Skills, r.Skills)

	return newRobot
}

func main() {
	fmt.Println("Hello Prototype Pattern")
	bot1 := &Robot{Name: "Alpha", Skills: []string{"Jump", "Run"}}

	bot2 := bot1.Clone()

	bot2.Skills = append(bot2.Skills, "Fly")

	fmt.Printf("Bot1: %s, Skills: %v\n", bot1.Name, bot1.Skills)
	fmt.Printf("Bot2: %s, Skills: %v\n", bot2.Name, bot2.Skills)
}
