package main

import "fmt"

type Employee interface {
	GetSalary() float64
}

// leaf
type Developer struct {
	name   string
	salary float64
}

func NewDeveloper(name string, salary float64) *Developer {
	return &Developer{name, salary}
}

func (d *Developer) GetSalary() float64 {
	return d.salary
}

// Composite
type Manager struct {
	name         string
	baseSalary   float64
	subOrdinates []Employee
}

func NewManager(name string, baseSalary float64) *Manager {
	return &Manager{name: name, baseSalary: baseSalary}
}

func (m *Manager) AddSubOrdinary(e Employee) {
	m.subOrdinates = append(m.subOrdinates, e)
}

func (m *Manager) GetSalary() float64 {
	total := m.baseSalary
	for _, e := range m.subOrdinates {
		total += e.GetSalary()
	}
	return total
}

func main() {
	fmt.Println("Hello Composite Pattern")

	midManager1 := NewManager("Mid-Manager 1", 2000)
	dev1 := NewDeveloper("Dev 1", 1000)
	dev2 := NewDeveloper("Dev 2", 1000)
	midManager1.AddSubOrdinary(dev1)
	midManager1.AddSubOrdinary(dev2)

	midManager2 := NewManager("Mid-Manager 2", 2000)
	dev3 := NewDeveloper("Dev 3", 1000)
	dev4 := NewDeveloper("Dev 4", 1000)
	midManager2.AddSubOrdinary(dev3)
	midManager2.AddSubOrdinary(dev4)

	midManager3 := NewManager("Mid-Manager 3", 2000)
	dev5 := NewDeveloper("Dev 5", 1000)
	dev6 := NewDeveloper("Dev 6", 1000)
	midManager3.AddSubOrdinary(dev5)
	midManager3.AddSubOrdinary(dev6)

	topManager := NewManager("Top-Manager", 5000)
	Assistant1 := NewDeveloper("Assistant 1", 1500)
	Assistant2 := NewDeveloper("Assistant 2", 1500)
	topManager.AddSubOrdinary(Assistant1)
	topManager.AddSubOrdinary(Assistant2)
	topManager.AddSubOrdinary(midManager1)
	topManager.AddSubOrdinary(midManager2)
	topManager.AddSubOrdinary(midManager3)

	fmt.Printf("Total organization Salary: %v", topManager.GetSalary())
}
