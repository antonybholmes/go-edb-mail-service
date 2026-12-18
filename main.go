package main

import (
	"context"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/antonybholmes/go-edb-mail-service/config"
	email "github.com/antonybholmes/go-mail"
	awsmail "github.com/antonybholmes/go-mail/aws"
	"github.com/antonybholmes/go-sys/env"
	"github.com/antonybholmes/go-sys/log"
	"github.com/antonybholmes/go-users/middleware"
	"github.com/antonybholmes/go-users/token"
	"github.com/antonybholmes/go-web"
	awsweb "github.com/antonybholmes/go-web/aws"
	webmiddleware "github.com/antonybholmes/go-web/middleware"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/gin-gonic/gin"

	webforms "github.com/antonybholmes/go-web/forms"

	// Importing this package sets GOMEMLIMIT automatically from the cgroup memory limit.
	// By default, it sets GOMEMLIMIT to 90% of the cgroup memory limit.
	// Set the AUTOMEMLIMIT environment variable to a ratio in (0.0, 1.0], or "off".
	_ "github.com/KimMachineGun/automemlimit"
)

// func initLogger() {
// 	fileLogger := &lumberjack.Logger{
// 		Filename:   fmt.Sprintf("logs/%s.log", consts.AppId),
// 		MaxSize:    10,   // Max size in MB before rotating
// 		MaxBackups: 3,    // Keep 3 backup files
// 		MaxAge:     7,    // Retain files for 7 days
// 		Compress:   true, // Compress old log files
// 	}

// 	multiWriter := io.MultiWriter(os.Stderr, fileLogger)

// 	logger := zerolog.New(multiWriter).With().Timestamp().Logger()

// 	// we use != development because it means we need to set the env variable in order
// 	// to see debugging work. The default is to assume production, in which case we use
// 	// lumberjack
// 	if os.Getenv("APP_ENV") != "development" {
// 		//zerolog.SetGlobalLevel(zerolog.InfoLevel)
// 		logger = zerolog.New(io.MultiWriter(zerolog.ConsoleWriter{Out: os.Stderr}, fileLogger)).With().Timestamp().Logger()
// 	}

// 	log.Logger = logger
// }

func setLocalTimeZone() {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	time.Local = loc
}

func main() {
	env.Load()
	// Set the local time zone to America/New_York
	setLocalTimeZone()

	log.SetAppName(config.AppId)

	ctx := context.Background()

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load AWS config")
	}

	appconfig := config.Load(ctx, awsCfg)

	sqsClient := sqs.NewFromConfig(awsCfg)

	emailHandler, err := NewEmailHandler(awsCfg, appconfig)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create email handler")
	}

	sqsStore := awsweb.NewSQSStore(sqsClient, appconfig.AWS.SQS.URLs.Mail)

	sqsConsumer, err := awsweb.NewSQSConsumer(sqsStore,
		appconfig.AWS.SQS.Threads,
		appconfig.AWS.SQS.WaitTimeSecs,
		appconfig.AWS.SQS.MaxReceiveCount,
	)

	// Create the email queue sending emails
	emailQueue := awsmail.NewSQSMailQueue(sqsClient,
		webforms.MustParseEmailAddress(appconfig.App.Email.From),
		appconfig.AWS.SQS.URLs.Mail)

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create email consumer")
	}

	var consumer email.QueueConsumer = awsmail.NewSQSEmailConsumer(sqsConsumer,
		emailHandler,
	)

	var wg sync.WaitGroup

	// Monitor email on queue
	wg.Go(func() {
		consumer.Consume(ctx)
	})

	runGin(appconfig, emailQueue)

	wg.Wait()
}

// runGin starts the HTTP server for email requests.
func runGin(appconfig *config.AppConfig, emailQueue email.MailQueue) {
	// once threads are working make a simple server to accept email requests
	// through an HTTP endpoint.

	if env.IsProduction() {
		log.Debug().Msg("running in production mode")
		gin.SetMode(gin.ReleaseMode)
	} else {
		log.Debug().Msg("running in development mode")
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()
	router.SetTrustedProxies(appconfig.App.TrustedProxies)

	router.Use(gin.Recovery())
	//router.Use(cors.New(corsConfig))                       // Check CORS first
	router.Use(webmiddleware.ErrorHandlerMiddleware()) // Handle errors early
	router.Use(webmiddleware.LoggingMiddleware())      // Log relevant requests only
	//outer.Use(otelgin.Middleware("edb-server"))           // Trace valid requests
	//router.Use(sessions.Sessions(cfg.Session.Name, store)) // Load sessions for routes that need them

	claimsParser := middleware.NewUserJWTParser(webmiddleware.NewJwtClaimsECDSAParser(appconfig.Auth.Keys.JwtES256PublicKey))

	jwtIsAccessTokenMiddleware := middleware.JWTIsSpecificTokenTypeMiddleware(token.TokenTypeAccess, claimsParser)

	v1Routes := router.Group("/v1")

	v1Routes.GET("/about",
		func(c *gin.Context) {
			c.JSON(http.StatusOK, web.AboutResp{
				Name:      config.AppName,
				Version:   appconfig.App.Version.Version,
				Build:     appconfig.App.Version.Build,
				Updated:   appconfig.App.Version.Updated,
				Copyright: config.Copyright,
			})
		})

	v1Routes.GET("/info",
		func(c *gin.Context) {
			web.MakeDataResp(c, "", web.InfoResp{
				Arch:   runtime.GOARCH,
				IpAddr: c.ClientIP(),
			})
		})

	sendRoutes := v1Routes.Group("/send", jwtIsAccessTokenMiddleware)

	emailRoutes := &EmailRoutes{emailQueue: emailQueue}

	sendRoutes.POST("/test", emailRoutes.TestRoute)

	router.Run(appconfig.App.Port)
}
