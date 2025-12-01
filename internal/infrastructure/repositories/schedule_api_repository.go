package repositories

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/group"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
	chrome "github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services/open_chrome_service"
)

type ScheduleAPIRepository struct {
	logger           logger.Logger
	baseUrl          string
	chromeSafeClient *chrome.SafeClient
}

type WhatSearch string

const (
	byGroup   WhatSearch = "groups"
	byTeacher WhatSearch = "teachers"
	byRoom    WhatSearch = "rooms"
)

func NewScheduleAPIRepository(logger logger.Logger, baseUrl string, chromeSafeClient *chrome.SafeClient) *ScheduleAPIRepository {
	return &ScheduleAPIRepository{
		logger:           logger,
		baseUrl:          baseUrl,
		chromeSafeClient: chromeSafeClient,
	}
}

func (s *ScheduleAPIRepository) FindByGroupId(id int, date string, state model.UserState) (*model.Schedule, error) {
	var url string

	switch state {
	case model.StateInputGroup:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&group=%d", s.baseUrl, date, id)
	case model.StateInputTeacher:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&teacher=%d", s.baseUrl, date, id)
	case model.StateInputRoom:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&cab=%d", s.baseUrl, date, id)
	}

	json := s.chromeSafeClient.OpenChromeSafe(url)

	schedule, err := s.parseSchedule([]byte(json), date, strconv.Itoa(id))
	if err != nil {
		s.logger.Error("failed get lessons array")
		return nil, fmt.Errorf("error parse schedule: %w", err)
	}

	return schedule, nil

}

// func (s *ScheduleAPIRepository) GetScheduleFromSGKAPi(name string, state model.UserState) (int, error) {

// }

func (s *ScheduleAPIRepository) GetGroupId(name string, state model.UserState) (int, error) {
	time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)

	var endPoint string
	switch state {
	case model.StateInputGroup:
		endPoint = string(byGroup)
	case model.StateInputTeacher:
		endPoint = string(byTeacher)
	case model.StateInputRoom:
		endPoint = string(byRoom)
	}

	link := s.baseUrl + "/api/" + endPoint
	s.logger.Info("", logger.Field{
		"link": link,
	})

	xmlResp := s.chromeSafeClient.OpenChromeSafe(link)

	var responseItems dto.ItemsResponse

	err := xml.Unmarshal([]byte(xmlResp), &responseItems)
	if err != nil {
		s.logger.Error("failed decode xml data", logger.Field{
			"error": err,
		})
		return 0, fmt.Errorf("error parse xml data from sgk api: %s", err)
	}

	for _, item := range responseItems.Items {
		if group.NormalizeString(name) == group.NormalizeString(item.Name) {
			s.logger.Info("find id ", logger.Field{
				"id": item.Id,
			})
			return item.Id, nil
		}
	}

	return 0, fmt.Errorf("group id not found")
}

func (s *ScheduleAPIRepository) FindByTeacherId(id int, date string) (*model.Schedule, error) {
	return nil, nil
}

func (s *ScheduleAPIRepository) GetTeacherId(name string) (int, error) {
	return 0, nil
}

func (s *ScheduleAPIRepository) parseSchedule(body []byte, date string, group string) (*model.Schedule, error) {
	var apiResponse dto.ScheduleResponse

	if err := json.Unmarshal(body, &apiResponse.Data); err != nil {
		s.logger.Error("failed unmarshal response body")
		return nil, fmt.Errorf("error unmarshal body: %w", err)
	}

	lessons := make([]model.Lesson, 0)

	for _, pairList := range apiResponse.Data {
		for _, lessonList := range pairList {
			for _, apiLesson := range lessonList {
				if apiLesson.Name == "" {
					continue
				}

				lesson := model.Lesson{
					Name:     apiLesson.Name,
					Pair:     apiLesson.Pair,
					Teachers: apiLesson.Teachers,
					Rooms:    apiLesson.Rooms,
					Zachet:   apiLesson.Zachet,
					Exam:     apiLesson.Exam,
					Group:    apiLesson.Group,
				}
				lessons = append(lessons, lesson)
				sort.Slice(lessons, func(i, j int) bool {
					if lessons[i].Pair != lessons[j].Pair {
						return lessons[i].Pair < lessons[j].Pair
					}
					return lessons[i].Pair < lessons[j].Pair
				})
			}
		}
	}

	scheduleDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		scheduleDate = time.Now()
	}

	return &model.Schedule{
		Lessons: lessons,
		Date:    scheduleDate,
		Group:   group,
	}, nil
}
