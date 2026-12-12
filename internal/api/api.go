package api

import (
	"fmt"

	"github.com/PlayingPossumHiss/possum_chat/internal/service/logger"
	"github.com/gin-gonic/gin"
)

type Api struct {
	service            *gin.Engine
	port               int
	getStyleUC         GetStyleUC
	listMessagesUC     ListMessagesUC
	bottomTextWidgetUC BottomTextWidgetUC
	onlineGetter       OnlineGetter
	screenTitle        ScreenTitle
	voter              Voter
	auctionService     AuctionService
	timer              Timer
}

func New(
	port int,
	getStyleUC GetStyleUC,
	timer Timer,
	listMessagesUC ListMessagesUC,
	bottomTextWidgetUC BottomTextWidgetUC,
	onlineGetter OnlineGetter,
	screenTitle ScreenTitle,
	voter Voter,
	auctionService AuctionService,
) *Api {
	gin.SetMode(gin.ReleaseMode)
	service := gin.New()
	service.Use(
		gin.LoggerWithWriter(
			gin.DefaultWriter,
			"/api/v1/messages",
			"/api/v1/logging_status",
			"/api/v1/widget_content",
			"/api/v1/auction/incoming_variants",
			"/api/v1/auction/variants",
			"/api/v1/auction/timer",
		),
		gin.Recovery(),
	)
	api := &Api{
		service:            service,
		getStyleUC:         getStyleUC,
		listMessagesUC:     listMessagesUC,
		bottomTextWidgetUC: bottomTextWidgetUC,
		onlineGetter:       onlineGetter,
		screenTitle:        screenTitle,
		auctionService:     auctionService,
		voter:              voter,
		timer:              timer,
		port:               port,
	}

	service.GET("/css/custom_style.css", api.cssCustomStyleCss)
	service.GET("/css/messages.css", api.cssMainStyleCss)

	service.GET("/api/v1/messages", api.apiV1Messages)
	service.GET("/api/v1/logging_status", api.apiV1LoggingStatus)
	service.GET("/api/v1/widget_content", api.apiV1WidgetContent)
	service.POST("/api/v1/command/message", api.apiV1CommandMessage)
	service.GET("/api/v1/command/message", api.apiV1CommandMessageGet)
	service.POST("/api/v1/command/start_election", api.apiV1CommandStartElection)
	service.POST("/api/v1/command/stop_election", api.apiV1CommandStopElection)

	service.GET("/api/v1/auction/variants", api.apiV1AuctionVariants)
	service.GET("/api/v1/auction/incoming_variants", api.apiV1AuctionIncomingVariants)
	service.POST("/api/v1/auction/variant", api.apiV1AuctionVariant)
	service.POST("/api/v1/auction/incoming_variant", api.apiV1AuctionIncomingVariant)
	service.DELETE("/api/v1/auction/variant/:id", api.apiV1AuctionDeleteVariant)
	service.DELETE("/api/v1/auction/incoming_variant/:id", api.apiV1AuctionDeleteIncomingVariant)
	service.POST("/api/v1/auction/incoming_to_variant", api.apiV1AuctionIncomingToVariant)
	service.POST("/api/v1/auction/variant/:id/add_sum", api.apiV1AuctionAddSum)
	service.POST("/api/v1/auction/variant/:id/rename", api.apiV1AuctionRename)
	service.POST("/api/v1/auction/out_one_variant", api.apiV1AuctionOutOneVariant)
	service.POST("/api/v1/auction/choose_winner", api.apiV1AuctionChooseWinner)
	service.POST("/api/v1/auction/reset_outs", api.apiV1AuctionResetOuts)
	service.POST("/api/v1/auction/reset", api.apiV1AuctionReset)
	service.GET("/api/v1/auction/timer", api.apiV1AuctionTimer)
	service.POST("/api/v1/auction/timer/start", api.apiV1AuctionTimerStart)
	service.POST("/api/v1/auction/timer/stop", api.apiV1AuctionTimerStop)
	service.POST("/api/v1/auction/timer/set", api.apiV1AuctionTimerSet)
	service.POST("/api/v1/auction/timer/add_seconds", api.apiV1AuctionTimerAddSeconds)

	service.StaticFile("js/common.js", "./static/js/common.js")
	service.StaticFile("js/messages.js", "./static/js/messages.js")
	service.StaticFile("messages.html", "./static/messages.html")
	service.StaticFile("commands_vote_app.html", "./static/commands_vote_app.html")
	service.StaticFile("js/commands_vote_app.js", "./static/js/commands_vote_app.js")
	service.StaticFile("commands_message_app.html", "./static/commands_message_app.html")
	service.StaticFile("js/commands_message_app.js", "./static/js/commands_message_app.js")
	service.StaticFile("messages_app.html", "./static/messages_app.html")
	service.StaticFile("js/widget.js", "./static/js/widget.js")
	service.StaticFile("css/widget.css", "./static/css/widget.css")
	service.StaticFile("css/mobile_app.css", "./static/css/mobile_app.css")
	service.StaticFile("auction_app.html", "./static/auction_app.html")
	service.StaticFile("js/auction_app.js", "./static/js/auction_app.js")
	service.StaticFile("css/auction_app.css", "./static/css/auction_app.css")
	service.StaticFile("auction_wheel.html", "./static/auction_wheel.html")
	service.StaticFile("js/auction_wheel.js", "./static/js/auction_wheel.js")
	service.StaticFile("css/auction_wheel.css", "./static/css/auction_wheel.css")
	service.StaticFile("widget.html", "./static/widget.html")
	service.Static("/img", "./static/img")

	return api
}

func (a *Api) Run() {
	go func() {
		logger.Info("starting self api")
		// Если что - этот вызов блокирующий
		err := a.service.Run(fmt.Sprintf(":%d", a.port))
		if err != nil {
			logger.Error(err)
		}
	}()
}
