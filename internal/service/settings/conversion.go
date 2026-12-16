package settings

import (
	"fmt"
	"time"

	"github.com/PlayingPossumHiss/possum_chat/internal/entity"
	app_errors "github.com/PlayingPossumHiss/possum_chat/internal/errors"
)

func configFromJson(src config) (entity.Config, error) {
	view, err := viewFromJson(src.View)
	if err != nil {
		err = fmt.Errorf("failed parse view for config: %w", err)

		return entity.Config{}, err
	}

	logging, err := loggingFromJson(src.Logging)
	if err != nil {
		err = fmt.Errorf("failed parse logging for config: %w", err)

		return entity.Config{}, err
	}

	lang, err := langFromJson(src.UI.Lang)
	if err != nil {
		err = fmt.Errorf("failed parse lang for config: %w", err)

		return entity.Config{}, err
	}

	return entity.Config{
		Connections: connectionsFromJson(src.Connections),
		Auction:     auctionFromJson(src.Auction),
		Statistic:   statisticFormJson(src.Statistic),
		Logging:     logging,
		View:        view,
		UI:          entity.ConfigUI{Lang: lang},
		Port:        src.Port,
		AppVersion:  appVerssion,
	}, nil
}

func statisticFormJson(src configStatistic) entity.ConfigStatistic {
	return entity.ConfigStatistic{
		UseStatictic:   src.UseStatictic,
		Path:           src.Path,
		MinutesToWrite: src.MinutesToWrite,
	}
}

func auctionFromJson(src configAuction) entity.ConfigAuction {
	return entity.ConfigAuction{
		ShowAuctionInWidget:             src.ShowAuctionInWidget,
		SecondsToSwitchVariantsInWidget: src.SecondsToSwitchVariantsInWidget,
	}
}

func loggingFromJson(src configLogging) (entity.ConfigLogging, error) {
	logLevel, err := logLevelFromJson(src.LogLevel)
	if err != nil {
		err = fmt.Errorf("failed parse log level for config: %w", err)

		return entity.ConfigLogging{}, err
	}

	return entity.ConfigLogging{
		LogPath:  src.LogPath,
		LogLevel: logLevel,
	}, nil
}

func logLevelFromJson(src configLogLevel) (entity.ConfigLogLevel, error) {
	switch src {
	case configLogLevelDebug:
		return entity.ConfigLogLevelDebug, nil
	case configLogLevelError:
		return entity.ConfigLogLevelError, nil
	case configLogLevelInfo:
		return entity.ConfigLogLevelInfo, nil
	case configLogLevelWarn:
		return entity.ConfigLogLevelWarn, nil
	}

	return 0, fmt.Errorf("%w: wrong log level %s", app_errors.ErrInvalidConfig, src)
}

func langToJson(src entity.ConfigLang) configLang {
	if src == entity.ConfigLangRu {
		return configLangRu
	}

	return configLangEn
}

func langFromJson(src configLang) (entity.ConfigLang, error) {
	switch src {
	case configLangEn:
		return entity.ConfigLangEn, nil
	case configLangRu:
		return entity.ConfigLangRu, nil
	}

	return 0, fmt.Errorf("%w: wrong lang %s", app_errors.ErrInvalidConfig, src)
}

func connectionsFromJson(src configConnections) entity.ConfigConnections {
	return entity.ConfigConnections{
		Youtube:        entity.ConfigYoutube{ChannelName: src.Youtube.ChannelName},
		Twitch:         entity.ConfigTwitch{ChannelName: src.Twitch.ChannelName},
		Kick:           entity.ConfigKick{ChannelName: src.Kick.ChannelName},
		VkPlayLive:     entity.ConfigVkPlayLive{ChannelName: src.VkPlayLive.ChannelName},
		DonationAlerts: entity.ConfigDonationAlerts{Token: src.DonationAlerts.Token},
	}
}

func viewFromJson(src configView) (entity.ConfigView, error) {
	timeToHideMessage, err := time.ParseDuration(src.TimeToHideMessage)
	if err != nil {
		err = fmt.Errorf("failed parse time to hide for config: %w", err)

		return entity.ConfigView{}, err
	}

	timeToDeleteMessage, err := time.ParseDuration(src.TimeToDeleteMessage)
	if err != nil {
		err = fmt.Errorf("failed parse time to delete for config: %w", err)

		return entity.ConfigView{}, err
	}

	cssMainStyle := cssMainStyleFromJson(src.CssMainStyle)

	return entity.ConfigView{
		CssStyle:            src.CssStyle,
		CssMainStyle:        cssMainStyle,
		TimeToHideMessage:   timeToHideMessage,
		TimeToDeleteMessage: timeToDeleteMessage,
		ShowUserCount:       src.ShowUserCount,
	}, nil
}

func cssMainStyleFromJson(src configMainStyle) entity.ConfigMainStyle {
	switch src {
	case configMainStyleSimpleBlock:
		return entity.ConfigMainStyleSimpleBlock
	case configMainStyleSimpleNoBg:
		return entity.ConfigMainStyleSimpleNoBg
	}

	return entity.ConfigMainStyleSimpleBlock
}

func configToJson(src entity.Config) config {
	return config{
		Connections: connctionsToJson(src.Connections),
		Logging: configLogging{
			LogPath:  src.Logging.LogPath,
			LogLevel: logLevelToJson(src.Logging.LogLevel),
		},
		View: configView{
			CssStyle:            src.View.CssStyle,
			CssMainStyle:        cssMainStyleToJson(src.View.CssMainStyle),
			TimeToHideMessage:   src.View.TimeToHideMessage.String(),
			TimeToDeleteMessage: src.View.TimeToDeleteMessage.String(),
			ShowUserCount:       src.View.ShowUserCount,
		},
		Statistic: staticticToJson(src.Statistic),
		UI:        configUI{Lang: langToJson(src.UI.Lang)},
		Auction:   autionToJson(src.Auction),
		Port:      src.Port,
		Version:   currentVersion,
	}
}

func staticticToJson(src entity.ConfigStatistic) configStatistic {
	return configStatistic{
		UseStatictic:   src.UseStatictic,
		Path:           src.Path,
		MinutesToWrite: src.MinutesToWrite,
	}
}

func autionToJson(src entity.ConfigAuction) configAuction {
	return configAuction{
		ShowAuctionInWidget:             src.ShowAuctionInWidget,
		SecondsToSwitchVariantsInWidget: src.SecondsToSwitchVariantsInWidget,
	}
}

func cssMainStyleToJson(src entity.ConfigMainStyle) configMainStyle {
	switch src {
	case entity.ConfigMainStyleSimpleBlock:
		return configMainStyleSimpleBlock
	case entity.ConfigMainStyleSimpleNoBg:
		return configMainStyleSimpleNoBg
	}

	return configMainStyleSimpleBlock
}

func connctionsToJson(src entity.ConfigConnections) configConnections {
	return configConnections{
		Youtube:        configYoutube{ChannelName: src.Youtube.ChannelName},
		Twitch:         configTwitch{ChannelName: src.Twitch.ChannelName},
		Kick:           configKick{ChannelName: src.Kick.ChannelName},
		VkPlayLive:     configVkPlayLive{ChannelName: src.VkPlayLive.ChannelName},
		DonationAlerts: configDonationAlerts{Token: src.DonationAlerts.Token},
	}
}

func logLevelToJson(src entity.ConfigLogLevel) configLogLevel {
	switch src {
	case entity.ConfigLogLevelDebug:
		return configLogLevelDebug
	case entity.ConfigLogLevelError:
		return configLogLevelError
	case entity.ConfigLogLevelInfo:
		return configLogLevelInfo
	case entity.ConfigLogLevelWarn:
		return configLogLevelWarn
	}

	return configLogLevelInfo
}
