package model

import "time"

type Schedule struct {
	Lessons []Lesson
	Date    time.Time
	Group   string
}

type Lesson struct {
	Name     string
	Pair     int
	Teachers []string
	Rooms    []string
	Zachet   int
	Exam int
	Group string
}
