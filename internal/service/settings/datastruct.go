package settings

import (
	"time"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
)

const (
	configPath = "./config.json"
)

var currentVersion = "1.5"

const appVerssion = "v1.3.2"

type config struct {
	Connections configConnections `json:"connections"`
	Logging     configLogging     `json:"loging"`
	View        configView        `json:"view"`
	Auction     configAuction     `json:"auction"`
	Statistic   configStatistic   `json:"statistic"`
	UI          configUI          `json:"ui"`
	Port        int               `json:"port"`
	Version     string            `json:"version"`
}

type configStatistic struct {
	UseStatictic   bool   `json:"use_statictic"`
	Path           string `json:"path"`
	MinutesToWrite int    `json:"minutes_to_write"`
}

type configAuction struct {
	ShowAuctionInWidget             bool `json:"show_auction_in_widget"`
	SecondsToSwitchVariantsInWidget int  `json:"seconds_to_switch_variants_in_widget"`
}

type configUI struct {
	Lang configLang `json:"lang"`
}

type configLang string

const (
	configLangEn configLang = "en"
	configLangRu configLang = "ru"
)

// ConfigConnection настройки подключений
type configConnections struct {
	Youtube        configYoutube        `json:"youtube"`
	Twitch         configTwitch         `json:"twitch"`
	Kick           configKick           `json:"kick"`
	VkPlayLive     configVkPlayLive     `json:"vk_play_live"`
	DonationAlerts configDonationAlerts `json:"donation_alerts"`
}

type configYoutube struct {
	ChannelName string `json:"channel_name"`
}

type configTwitch struct {
	ChannelName string `json:"channel_name"`
}

type configKick struct {
	ChannelName string `json:"channel_name"`
}

type configVkPlayLive struct {
	ChannelName string `json:"channel_name"`
}

type configDonationAlerts struct {
	Token string `json:"token"`
}

type configView struct {
	CssStyle            string          `json:"css_style"`
	CssMainStyle        configMainStyle `json:"main_style"`
	TimeToHideMessage   string          `json:"time_to_hide_message"`
	TimeToDeleteMessage string          `json:"time_to_delete_message"`
	ShowUserCount       bool            `json:"show_user_count"`
}

type configMainStyle string

const (
	configMainStyleSimpleBlock configMainStyle = "simple_block"
	configMainStyleSimpleNoBg  configMainStyle = "simple_no_bg"
)

type configLogging struct {
	LogPath  string         `json:"log_path"`
	LogLevel configLogLevel `json:"level"`
}

type configLogLevel string

const (
	configLogLevelDebug configLogLevel = "DEBUG"
	configLogLevelInfo  configLogLevel = "INFO"
	configLogLevelWarn  configLogLevel = "WARN"
	configLogLevelError configLogLevel = "ERROR"
)

var defaultConfig = entity.Config{
	Connections: entity.ConfigConnections{},
	Logging:     entity.ConfigLogging{LogLevel: entity.ConfigLogLevelInfo},
	View: entity.ConfigView{
		TimeToHideMessage:   3 * time.Minute, //nolint
		TimeToDeleteMessage: time.Hour,
	},
	Port: 8081, //nolint
	UI: entity.ConfigUI{
		Lang: entity.ConfigLangEn,
	},
}
