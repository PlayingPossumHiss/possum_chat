package timer

import "time"

type Service struct {
	border time.Time
}

func New() *Service {
	return &Service{}
}

func (s *Service) AddSeconds(seconds int64) {
	if s.border.IsZero() {
		return
	}

	s.border.Add(-time.Second * time.Duration(seconds))
}

func (s *Service) SetTimerInSeconds(seconds int64) {
	s.border = time.Now().Add(time.Second * time.Duration(seconds))
}

func (s *Service) ResetTimer() {
	s.border = time.Time{}
}

func (s *Service) GetTimerInSeconds() int64 {
	val := time.Until(s.border)
	if val < 0 {
		return 0
	}

	return int64(val.Seconds())
}
