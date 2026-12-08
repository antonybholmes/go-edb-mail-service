package config

import (
	"context"
	"crypto"
	"os"

	"github.com/antonybholmes/go-sys/auth"
	"github.com/antonybholmes/go-sys/log"
	awsweb "github.com/antonybholmes/go-web/aws"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"

	"github.com/antonybholmes/go-sys"
	"github.com/antonybholmes/go-sys/env"
	"go.yaml.in/yaml/v4"
)

type AppConfig struct {
	Redis struct {
		Addr     string `yaml:"-"`
		Password string `yaml:"-"`
	} `yaml:"-"`
	App struct {
		Email struct {
			From       string `yaml:"from"`
			DoNotReply string `yaml:"doNotReply"`
		} `yaml:"email"`
		Port           string   `yaml:"port"`
		TrustedProxies []string `yaml:"trustedProxies"`

		Version sys.VersionInfo `yaml:"-"`
	} `yaml:"app"`
	Auth struct {
		Keys struct {
			JwtES256PublicKey crypto.PublicKey `yaml:"-"`
		} `yaml:"-"`
		URLS struct {
			SignIn      string `yaml:"signIn"`
			VerifyEmail string `yaml:"verifyEmail"`
		} `yaml:"urls"`
	} `yaml:"-"`
	AWS struct {
		SQS struct {
			URLs struct {
				Mail string `yaml:"-"`
			} `yaml:"urls"`
			Threads         int `yaml:"threads"`
			WaitTimeSecs    int `yaml:"waitTimeSecs"`
			MaxReceiveCount int `yaml:"maxReceiveCount"`
		} `yaml:"sqs"`
	} `yaml:"aws"`
}

const (
	Copyright  = "Copyright (C) 2026 Antony Holmes"
	AppId      = "edb-mail-service"
	AppName    = "Experiments Mail Service"
	ConfigFile = "config.yaml"
)

func loadYaml() AppConfig {
	data, err := os.ReadFile(ConfigFile)

	if err != nil {
		log.Fatal().Msgf("failed to read config file: %v", err)
	}

	var cfg AppConfig

	if err := yaml.Load(data, &cfg); err != nil {
		log.Fatal().Msgf("failed to parse config file: %v", err)
	}

	return cfg
}

// Load reads the configuration from the YAML file and environment variables.
func Load(ctx context.Context, awsCfg aws.Config) *AppConfig {

	cfg := loadYaml()
	//env.Load("version.env")

	//Version = os.Getenv("VERSION")
	//Updated = os.Getenv("UPDATED")
	//Copyright = os.Getenv("COPYRIGHT")
	cfg.Auth.URLS.VerifyEmail = env.EnvOrMust("URL_VERIFY_EMAIL", cfg.Auth.URLS.VerifyEmail)

	//RedisAddr = os.Getenv("REDIS_ADDR")
	//RedisPassword = os.Getenv("REDIS_PASSWORD")

	//SqsQueueURL = aws.String(os.Getenv("AWS_SQS_QUEUE_URL"))

	cfg.Auth.URLS.SignIn = env.EnvOrMust("URL_SIGN_IN", cfg.Auth.URLS.SignIn)

	cfg.Redis.Addr = env.EnvOrMust("REDIS_ADDR", cfg.Redis.Addr)
	cfg.Redis.Password = env.EnvOrMust("REDIS_PASSWORD", cfg.Redis.Password)

	cfg.App.Version = sys.Must(sys.LoadVersionInfo("version.json"))

	// load some keys

	publicKey, err := auth.LoadPublicPEM("jwt.es256.public.pem")

	if err != nil {
		log.Fatal().Msgf("%s", err)
	}

	cfg.Auth.Keys.JwtES256PublicKey = publicKey

	ssmClient := ssm.NewFromConfig(awsCfg)
	ssmMailStore := awsweb.NewSSMStore(ssmClient, "/edb-mail-service")
	ssmMailSettingsStore := awsweb.NewSSMSettingsStore(ssmMailStore)

	cfg.AWS.SQS.URLs.Mail = ssmMailSettingsStore.GetSecureAutoSetting(ctx, "/aws/sqs/urls/mail")

	return &cfg
}

// func Instance() *AppConfig {
// 	once.Do(func() {
// 		cfg = Load()
// 	})

// 	return cfg
// }
