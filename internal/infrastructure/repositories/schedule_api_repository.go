package repositories

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/dto"
)

type ScheduleAPIRepository struct {
	logger     repo.Logger
	baseUrl    string
	groupIdUrl string
	client     *http.Client
}

func NewScheduleAPIRepository(logger repo.Logger, baseUrl string) *ScheduleAPIRepository {
	return &ScheduleAPIRepository{
		logger:  logger,
		baseUrl: baseUrl,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *ScheduleAPIRepository) FindByGroupId(id int, date string) (*model.Schedule, error) {
	url := fmt.Sprintf("%s/get-rasp?date=%s&group=%d", s.baseUrl, date, id)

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

func (s *ScheduleAPIRepository) GetGroupId(group string) (int, error) {
	resp, err := s.client.Get(s.groupIdUrl)
	if err != nil {
		s.logger.Error(fmt.Sprintf("failed get response from %s", s.groupIdUrl))
		return 0, fmt.Errorf("error call groupId api: %s", err)
	}

	resp.Body.Close()
	return 0, nil
}
