package statistic

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	"github.com/PlayingPossumHiss/possum_chat/internal/service/logger"
)

type Service struct {
	csvSaver      CsvSaver
	onlineGetter  OnlineGetter
	configStorage ConfigStorage
	currentData   map[entity.Source]entity.StatisticElement
	mx            *sync.Mutex
	iterationTime time.Time
	pathToSave    string
	isEnabled     bool
}

func New(
	csvSaver CsvSaver,
	onlineGetter OnlineGetter,
	configStorage ConfigStorage,
) *Service {
	service := &Service{
		csvSaver:      csvSaver,
		onlineGetter:  onlineGetter,
		configStorage: configStorage,
		currentData:   map[entity.Source]entity.StatisticElement{},
		mx:            &sync.Mutex{},
		pathToSave:    configStorage.Config().Statistic.Path,
		isEnabled:     configStorage.Config().Statistic.UseStatictic,
	}
	service.iterationTime = time.Now().Truncate(service.intervalToFlush())

	go func() {
		service.init()
	}()

	return service
}

func (s *Service) intervalToFlush() time.Duration {
	return time.Minute * time.Duration(s.configStorage.Config().Statistic.MinutesToWrite)
}

func (s *Service) init() error {
	if !s.isEnabled {
		return nil
	}

	err := s.csvSaver.Create(
		s.pathToSave,
		[]string{
			"created at",
			"source",
			"online",
			"comments",
			"chat members",
		},
	)
	if err != nil {
		return fmt.Errorf("error on create file for statictic")
	}

	tiker := time.NewTicker(s.intervalToFlush())
	go func() {
		for range tiker.C {
			err := s.checkAndSaveStatictic()
			if err != nil {
				logger.Error("error on save statistic: %w", err)
			}
		}
	}()

	return nil
}

func (s *Service) Handle(_ context.Context, message entity.Message) error {
	if !s.isEnabled {
		return nil
	}

	s.mx.Lock()
	defer s.mx.Unlock()

	staticticElement, ok := s.currentData[message.Source]
	if !ok {
		staticticElement = entity.StatisticElement{
			Source:      message.Source,
			ChatMembers: make(map[string]struct{}),
			CreatedAt:   s.iterationTime,
		}
	}
	staticticElement.Comments++
	staticticElement.ChatMembers[message.User] = struct{}{}
	s.currentData[message.Source] = staticticElement

	return nil
}

func (s *Service) checkAndSaveStatictic() error {
	rowsTime := s.iterationTime

	dataToSave := s.getStaticticToSave()
	onlineBySorce := s.onlineGetter.GetOnline()

	for i := range dataToSave {
		online, ok := onlineBySorce[dataToSave[i].Source]
		if ok {
			dataToSave[i].Online = online
			delete(onlineBySorce, dataToSave[i].Source)
		}
	}
	for source, online := range onlineBySorce {
		if online == 0 {
			continue
		}
		dataToSave = append(dataToSave, entity.StatisticElement{
			CreatedAt: rowsTime,
			Source:    source,
			Online:    online,
		})
	}

	if len(dataToSave) == 0 {
		return nil
	}

	csvRows := make([][]string, 0, len(dataToSave))
	for _, dataElement := range dataToSave {
		row := make([]string, 0, 5)
		row = append(
			row,
			dataElement.CreatedAt.Format(time.DateTime),
			dataElement.Source.String(),
			strconv.FormatInt(dataElement.Online, 10),
			strconv.FormatInt(dataElement.Comments, 10),
			strconv.Itoa(len(dataElement.ChatMembers)),
		)
		csvRows = append(csvRows, row)
	}

	err := s.csvSaver.Append(
		s.pathToSave,
		csvRows,
	)
	if err != nil {
		return fmt.Errorf("error on save statistic: %w", err)
	}

	return nil
}

func (s *Service) getStaticticToSave() []entity.StatisticElement {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.iterationTime = time.Now().Truncate(s.intervalToFlush())

	if len(s.currentData) == 0 {
		return nil
	}

	result := slices.Collect(maps.Values(s.currentData))
	s.currentData = map[entity.Source]entity.StatisticElement{}

	return result
}
