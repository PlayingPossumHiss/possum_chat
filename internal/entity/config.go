package entity

import "time"

// Config настройки сервиса
type Config struct {
	Connections ConfigConnections
	Logging     ConfigLogging
	View        ConfigView
	UI          ConfigUI
	Auction     ConfigAuction
	Statistic   ConfigStatistic
	Port        int
	AppVersion  string
}

type ConfigStatistic struct {
	UseStatictic   bool
	Path           string
	MinutesToWrite int
}

type ConfigAuction struct {
	ShowAuctionInWidget             bool
	SecondsToSwitchVariantsInWidget int
}

type ConfigUpdateOption func(*Config)

type ConfigUI struct {
	Lang ConfigLang
}

type ConfigLang byte

const (
	ConfigLangEn ConfigLang = iota + 1
	ConfigLangRu
)

type ConfigMainStyle byte

const (
	ConfigMainStyleSimpleBlock ConfigMainStyle = iota + 1
	ConfigMainStyleSimpleNoBg
)

// ConfigConnection настройки подключений
type ConfigConnections struct {
	Youtube        ConfigYoutube
	Twitch         ConfigTwitch
	Kick           ConfigKick
	VkPlayLive     ConfigVkPlayLive
	DonationAlerts ConfigDonationAlerts
}

type ConfigYoutube struct {
	ChannelName string
}

type ConfigKick struct {
	ChannelName string
}

type ConfigTwitch struct {
	ChannelName string
}

type ConfigVkPlayLive struct {
	ChannelName string
}

type ConfigDonationAlerts struct {
	Token string
}

// ConfigView настройки отображения виджета OBS
type ConfigView struct {
	CssStyle            string
	CssMainStyle        ConfigMainStyle
	TimeToHideMessage   time.Duration
	TimeToDeleteMessage time.Duration
	ShowUserCount       bool
}

type ConfigLogging struct {
	LogPath  string
	LogLevel ConfigLogLevel
}

type ConfigLogLevel byte

const (
	ConfigLogLevelDebug ConfigLogLevel = iota + 1
	ConfigLogLevelInfo
	ConfigLogLevelWarn
	ConfigLogLevelError
)
