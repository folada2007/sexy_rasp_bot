package dto

type ScheduleResponse struct {
	Data map[string]map[string][]Lessons `json:"-"`
}

type Lessons struct {
	ID       int      `json:"id"`
	Group    string   `json:"groupName"`
	Name     string   `json:"disciplineName"`
	Teachers []string `json:"teacherName"`
	Rooms    []string `json:"cab"`
	Pair     int      `json:"pair"`
	Number   int      `json:"number"`
	Zachet   int      `json:"zachet"`
	Exam     int      `json:"exam"`
}
