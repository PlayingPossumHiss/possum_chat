package statistic

import "github.com/PlayingPossumHiss/possum_chat/internal/entity"

type CsvSaver interface {
	Create(path string, rows []string) error
	Append(path string, rows [][]string) error
}

type OnlineGetter interface {
	GetOnline() map[entity.Source]int64
}

type ConfigStorage interface {
	Config() entity.Config
}
