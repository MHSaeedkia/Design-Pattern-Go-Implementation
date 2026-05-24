package main

import "fmt"

type WebPage interface {
	GetContext() string
}

type Theme interface {
	GetColor() string
}

type About struct {
	theme Theme
}

func NewAbout(theme Theme) WebPage {
	return &About{theme}
}

func (a *About) GetContext() string {
	return fmt.Sprintf("About page in %s", a.theme.GetColor())
}

type Careers struct {
	theme Theme
}

func NewCareers(theme Theme) WebPage {
	return &Careers{theme}
}

func (c *Careers) GetContext() string {
	return fmt.Sprintf("Careers page in %s", c.theme.GetColor())
}

type DarkTheme struct{}

func (d *DarkTheme) GetColor() string {
	return "Dark theme"
}

type LightTheme struct{}

func (d *LightTheme) GetColor() string {
	return "Light theme"
}

func main() {
	fmt.Println("Hello Bridge Pattern")

	darkTheme := &DarkTheme{}
	lightTheme := &LightTheme{}
	about := NewAbout(darkTheme)
	careers := NewCareers(lightTheme)

	fmt.Println(about.GetContext())
	fmt.Println(careers.GetContext())
}
