package model

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type DaySchedule struct {
	ByPair         map[string]string `json:"by_pair"`
	ByNumberLesson map[string]string `json:"by_number_lesson"`
}

type Schedule struct {
	Lessons []Lesson
	Date    time.Time
	Group   string
}

type Lesson struct {
	Time     string
	Name     string
	Pair     float64
	Teachers []string
	Rooms    []string
	Zachet   int
	Exam     int
	Group    string
}

func (l *Lesson) SetDefaultTime() {
	var data map[string]DaySchedule

	byte, _ := os.ReadFile("rasp_time.json")

	json.Unmarshal(byte, &data)

	defaultDay := data["default"]

	buildStringFromFloat64 := fmt.Sprintf("%g", l.Pair)

	if time, ok := defaultDay.ByPair[buildStringFromFloat64]; ok {
		l.Time = time
	} else {
		if timeLesson, okLesson := defaultDay.ByNumberLesson[buildStringFromFloat64]; okLesson {
			l.Time = timeLesson
		}else{
			l.Time = "админ снова проебался со временем"
		}
	}
}

func (l *Lesson) SetMondeyTime() {
	var data map[string]DaySchedule

	byte, _ := os.ReadFile("rasp_time.json")

	json.Unmarshal(byte, &data)

	monday := data["monday"]

	buildStringFromFloat64 := fmt.Sprintf("%g", l.Pair)

	if time, ok := monday.ByPair[buildStringFromFloat64]; ok {
		l.Time = time
	} else {
		if timeLesson, okLesson := monday.ByNumberLesson[buildStringFromFloat64]; okLesson {
			l.Time = timeLesson
		}else{
			l.Time = "админ снова проебался со временем"
		}
	}
}
