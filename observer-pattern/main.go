package main

import "fmt"

type JobPost struct {
	title string
}

func NewJobPost(title string) JobPost {
	return JobPost{title}
}

func (jp *JobPost) GetTitle() string {
	return jp.title
}

type JobSeeker struct {
	name string
}

func NewJobSeeker(name string) JobSeeker {
	return JobSeeker{name}
}

func (js *JobSeeker) OnJobPosted(job JobPost) {
	fmt.Printf("Hi %s! New job posted: %s\n", js.name, job.GetTitle())
}

type JobCategory struct {
	observers []JobSeeker
}

func (jc *JobCategory) Notify(jobPost JobPost) {
	for _, observer := range jc.observers {
		observer.OnJobPosted(jobPost)
	}
}

func (jc *JobCategory) Attach(observer JobSeeker) {
	jc.observers = append(jc.observers, observer)
}

func (jc *JobCategory) AddJob(jobPost JobPost) {
	jc.Notify(jobPost)
}

func main() {
	fmt.Println("Hello Observer Pattern")

	user1 := NewJobSeeker("Ali")
	user2 := NewJobSeeker("Hasan")

	jobPost := &JobCategory{}
	jobPost.Attach(user1)
	jobPost.Attach(user2)

	jobPost.AddJob(NewJobPost("Software Engineer at IBM"))
}
