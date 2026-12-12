package timer

import (
	"sync"
	"time"
)

type Service struct {
	secondLeft int64
	isStopped  bool
	mx         sync.Mutex
}

func New() *Service {
	s := &Service{
		mx:        sync.Mutex{},
		isStopped: true,
	}

	go s.init()

	return s
}

func (s *Service) init() {
	tiker := time.NewTicker(time.Second)
	for range tiker.C {
		s.mx.Lock()
		if !s.isStopped && s.secondLeft > 0 {
			s.secondLeft--
			if s.secondLeft == 0 {
				// Дошли до нуля — отсчёт останавливается сам.
				s.isStopped = true
			}
		}
		s.mx.Unlock()
	}
}

func (s *Service) Start() {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.isStopped = false
}

func (s *Service) Stop() {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.isStopped = true
}

func (s *Service) AddSeconds(seconds int64) {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.secondLeft += seconds
}

func (s *Service) SetTimerInSeconds(seconds int64) {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.secondLeft = seconds
}

func (s *Service) ResetTimer() {
	s.mx.Lock()
	defer s.mx.Unlock()

	s.secondLeft = 0
}

func (s *Service) GetTimerInSeconds() int64 {
	// тут на гонку в целом как будто бы плевать
	if s.secondLeft < 0 {
		return 0
	}

	return s.secondLeft
}

// IsRunning сообщает, запущен ли отсчёт (Start вызван и Stop после него — нет).
func (s *Service) IsRunning() bool {
	return !s.isStopped
}
