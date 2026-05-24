package main

import "fmt"

// --------------- Factory Method ---------------
type Interviewer interface {
	askQuestions()
}

type Developer struct{}

func NewDeveloper() Interviewer {
	return &Developer{}
}

func (d *Developer) askQuestions() {
	fmt.Println("Asking about design patterns")
}

type CommunityExecutive struct{}

func NewCommunityExecutive() Interviewer {
	return &CommunityExecutive{}
}

func (ce *CommunityExecutive) askQuestions() {
	fmt.Println("Asking about community building")
}

type HiringManager interface {
	MakeInterviewer() Interviewer
	TakeInterview()
}

type DevelopmentManager struct{}

func NewDevelopmentManager() HiringManager {
	return &DevelopmentManager{}
}

func (dm *DevelopmentManager) MakeInterviewer() Interviewer {
	return &Developer{}
}

func (dm *DevelopmentManager) TakeInterview() {
	interviewer := dm.MakeInterviewer()
	interviewer.askQuestions()
}

type MarketingManager struct{}

func NewMarketingManager() HiringManager {
	return &MarketingManager{}
}

func (mm *MarketingManager) MakeInterviewer() Interviewer {
	return &CommunityExecutive{}
}

func (mm *MarketingManager) TakeInterview() {
	interviewer := mm.MakeInterviewer()
	interviewer.askQuestions()
}
