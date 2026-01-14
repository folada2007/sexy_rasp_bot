package repositories

import (
	"encoding/json"
	"encoding/xml"
	"errors"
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
	byRoom    WhatSearch = "cabs"
)

func NewScheduleAPIRepository(logger logger.Logger, baseUrl string, chromeSafeClient *chrome.SafeClient) *ScheduleAPIRepository {
	return &ScheduleAPIRepository{
		logger:           logger,
		baseUrl:          baseUrl,
		chromeSafeClient: chromeSafeClient,
	}
}
func (s *ScheduleAPIRepository) FindScheduleWithParams(id int, date string, state model.UserState) (*model.Schedule, error) {
	var url string

	switch state {
	case model.StateInputGroup:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&group=%d", s.baseUrl, date, id)
	case model.StateInputTeacher:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&teacher=%d", s.baseUrl, date, id)
	case model.StateInputRoom:
		url = fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&cab=%d", s.baseUrl, date, id)
	}

	content := s.chromeSafeClient.OpenChromeSafe(url)

	if s.chromeSafeClient.IsCaptcha(content) {
		return nil, fmt.Errorf("captcha detected: %w", model.ErrCaptcha)
	}

	schedule, err := parseSchedule([]byte(content), date, strconv.Itoa(id))
	if err != nil {
		if errors.Is(err, model.ErrScheduleNotFound) {
			return nil, model.ErrScheduleNotFound
		}
		s.logger.Warn("failed get lessons array", logger.Field{
			"group_id": id,
			"error":    err,
		})
		return nil, fmt.Errorf("error parse schedule: %s", err)
	}

	return schedule, nil

}

func (s *ScheduleAPIRepository) FindScheduleByCabinet(cabinet string, date string) (*model.Schedule, error) {
	url := fmt.Sprintf("%s/schedule/api/get-rasp?date=%s&cab=%s", s.baseUrl, date, cabinet)

	content := s.chromeSafeClient.OpenChromeSafe(url)

	if s.chromeSafeClient.IsCaptcha(content) {
		return nil, fmt.Errorf("captcha detected: %w", model.ErrCaptcha)
	}

	schedule, err := parseSchedule([]byte(content), date, cabinet)
	if err != nil {
		return nil, fmt.Errorf("error parse schedule: %s", err)
	}

	return schedule, nil
}

func (s *ScheduleAPIRepository) GetScheduleId(name string, state model.UserState) (int, error) {
	time.Sleep(time.Duration(rand.Intn(400)+200) * time.Millisecond)

	var endPoint string
	switch state {
	case model.StateInputGroup:
		endPoint = string(byGroup)
	case model.StateInputTeacher:
		endPoint = string(byTeacher)
	}

	link := s.baseUrl + "/api/" + endPoint
	s.logger.Info("", logger.Field{
		"link": link,
	})

	content := s.chromeSafeClient.OpenChromeSafe(link)

	if s.chromeSafeClient.IsCaptcha(content) {
		return 0, fmt.Errorf("captcha detected: %w", model.ErrCaptcha)
	}

	var responseItems dto.ItemsResponse

	err := xml.Unmarshal([]byte(content), &responseItems)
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

func (s *ScheduleAPIRepository) GetCabinet(name string) (string, error) {
	link := s.baseUrl + "/api/" + string(byRoom)

	content := s.chromeSafeClient.OpenChromeSafe(link)

	if s.chromeSafeClient.IsCaptcha(content) {
		return "", fmt.Errorf("captcha detected: %w", model.ErrCaptcha)
	}

	var cabinetItemsResponse = dto.CabinetItemsResponse{}

	err := xml.Unmarshal([]byte(content), &cabinetItemsResponse)
	if err != nil {
		s.logger.Error("failed decode xml data", logger.Field{
			"error": err,
		})
		return "", fmt.Errorf("error parse xml data from sgk api: %s", err)
	}

	for _, item := range cabinetItemsResponse.Items {
		if group.NormalizeString(name) == group.NormalizeString(item) {
			s.logger.Info("find id ", logger.Field{
				"cab": item,
			})
			return item, nil
		}
	}
	return "", fmt.Errorf("group id not found")
}

func parseSchedule(body []byte, date string, groupName string) (*model.Schedule, error) {
	var apiResponse dto.ScheduleResponse

	if len(body) <= 2 {
		return nil, model.ErrScheduleNotFound
	}

	if err := json.Unmarshal(body, &apiResponse.Data); err != nil {
		return nil, fmt.Errorf("error unmarshal body: %w", err)
	}

	lessons := make([]model.Lesson, 0)

	for _, pairList := range apiResponse.Data {
		for _, lessonList := range pairList {
			for _, apiLesson := range lessonList {
				if apiLesson.Name == "" {
					continue
				}

				normalizePair := group.NormalizePairAndNumber(apiLesson.Pair, apiLesson.Number)

				lesson := model.Lesson{
					Name:     apiLesson.Name,
					Pair:     normalizePair,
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
		Group:   groupName,
	}, nil
}
