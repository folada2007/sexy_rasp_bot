package repositories

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/group"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/repositories/middleware"
)

type ScheduleAPIRepository struct {
	logger  logger.Logger
	baseUrl string
	client  *http.Client
}

type WhatSearch string

const (
	byGroup   WhatSearch = "groups"
	byTeacher WhatSearch = "teachers"
	byRoom    WhatSearch = "rooms"
)

func NewScheduleAPIRepository(logger logger.Logger, baseUrl string) *ScheduleAPIRepository {
	trp := middleware.Chain(
		middleware.WithDefaultHeaders,
	)

	return &ScheduleAPIRepository{
		logger:  logger,
		baseUrl: baseUrl,
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: trp,
		},
	}
}

func (s *ScheduleAPIRepository) FindByGroupId(id int, date string) (*model.Schedule, error) {
	url := fmt.Sprintf("https://mfc.samgk.ru/schedule/api/get-rasp?date=%s&group=%d", date, id)

	resp, err := s.client.Get(url)
	if err != nil {
		s.logger.Debug("failed called sgk api")
		return nil, fmt.Errorf("API request failed: %w", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("failed read body response: ")
		return nil, fmt.Errorf("error read body: %w", err)
	}

	schedule, err := s.parseSchedule(body, date, strconv.Itoa(id))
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

	link := s.baseUrl + endPoint
	s.logger.Info("", logger.Field{
		"link": link,
	})

	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		return 0, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var responseItems dto.ItemsResponse

	err = xml.NewDecoder(resp.Body).Decode(&responseItems)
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
