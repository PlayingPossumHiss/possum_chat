package entity

import "time"

type StatisticElement struct {
	CreatedAt   time.Time
	Source      Source
	Online      int64
	Comments    int64
	ChatMembers map[string]struct{}
}
