package entity

import "time"

type Message struct {
	ID        string
	Source    Source
	User      string
	Content   []MessageContentItem
	CreatedAt time.Time
	Sum       *int64
}

// TODO: возможно сделать как one of в protobuf, ну да ладно
type MessageContentItem struct {
	Type  MessageContentItemType
	Value string
}

type MessageContentItemType byte

const (
	MessageContentItemTypeText MessageContentItemType = iota + 1
	MessageContentItemTypeImage
	MessageContentItemTypeMetainfo
)

type Source byte

const (
	SourceYoutube Source = iota + 1
	SourceTwitch
	SourceKick
	SourceVkPlayLive
	SourceDonationAlerts
)

func (s Source) KeyIsSecret() bool {
	return s == SourceDonationAlerts
}

func (s Source) String() string {
	switch s {
	case SourceKick:
		return "kick"
	case SourceDonationAlerts:
		return "donation alerts"
	case SourceTwitch:
		return "twitch"
	case SourceVkPlayLive:
		return "vk play"
	case SourceYoutube:
		return "youtube"
	}

	return ""
}
