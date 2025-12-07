package model

import "time"

type Schedule struct {
	Lessons []Lesson
	Date    time.Time
	Group   string
}

type Lesson struct {
	Time     string
	Name     string
	Pair     int
	Teachers []string
	Rooms    []string
	Zachet   int
	Exam     int
	Group    string
}

func (l *Lesson) SetDefaultTime() {
	switch l.Pair {
	case 1:
		l.Time = "8:00 - 9:40"
	case 2:
		l.Time = "09:50 - 11:30"
	case 3:
		l.Time = "12:00 - 13:40"
	case 4:
		l.Time = "13:50 - 15:30"
	case 5:
		l.Time = "15:40 - 17:20"
	case 6:
		l.Time = "17:30 - 19:10"
	case 7:
		l.Time = "12:00 - 13:40"
	}
}

func (l *Lesson) SetChangedTime() {
	switch l.Pair {
	case 1:
		l.Time = "08:55 - 10:35"
	case 2:
		l.Time = "10:45 - 12:45"
	case 3:
		l.Time = " 12:55 - 14:35"
	case 4:
		l.Time = "14:45 - 16:25"
	case 5:
		l.Time = "16:35 - 18:15"
	case 6:
		l.Time = "18:25 - 20:05"
	case 7:
		l.Time = "20:15 - 00:00"
	}
}
