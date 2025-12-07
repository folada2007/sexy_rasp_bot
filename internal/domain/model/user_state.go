package model

type UserState string

const (
	StateIdle             UserState = "idle"
	StateSelectSearchType UserState = "select_search_type"
	StateInputGroup       UserState = "input_group"
	StateInputTeacher     UserState = "input_teacher"
	StateInputRoom        UserState = "input_room"
	StateSelectDate       UserState = "select_date"
)

type User struct {
	Id         int
	UserName   string
	State      UserState
	SearchType UserState
	Query      string
	Date       string
}
