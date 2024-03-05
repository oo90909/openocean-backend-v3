package config

import (
	"context"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/yaml.v3"
)

type ChainConfig struct {
	WsUrl                  string   `yaml:"websocketUrl"`
	RpcUrl                 string   `yaml:"jsonRpcUrl"`
	CollaborateRpcUrls     []string `yaml:"collaborateRpcUrls"`
	ExchangeContract       string   `yaml:"exchangeContract"`
	CallerContract         string   `yaml:"callerContract"`
	StateContract          string   `yaml:"stateContract"`
	UseOffchainOracle      bool     `yaml:"useOffchainOracle"`
	OffchainOracleContract string   `yaml:"offchainOracleContract"`
	Debug                  bool     `yaml:"debug"`
}

type config struct {
	Host  string `yaml:"host"`
	Redis struct {
		Host     string `yaml:"host"`
		Password string `yaml:"password"`
	} `yaml:"redis"`
	StorageServer string `yaml:"storageServer"`
	Log           struct {
		Path  string        `yaml:"path"`
		Level zerolog.Level `yaml:"level"`
	} `yaml:"log"`
	Chains map[string]ChainConfig `yaml:",inline"`
}

const (
	EnvProduction  = "production"
	EnvTest        = "test"
	EnvDevelopment = "development"
)

var globalConfig config

func Global() *config {
	return &globalConfig
}

func (conf *config) InitGlobalLogger() error {
	return InitGlobalLogger(conf.Log.Path, conf.Log.Level)
}

func Env() string {
	env := os.Getenv("GO_ENV")
	switch strings.ToLower(env) {
	case "prod", "production":
		return EnvProduction
	case "test":
		return EnvTest
	default:
		return EnvDevelopment
	}
}

func Production() bool {
	return Env() == EnvProduction
}

func Host() string {
	conf := Global()
	return conf.Host
}

func Redis() (host string, password string) {
	conf := Global()
	host, password = conf.Redis.Host, conf.Redis.Password
	return
}

func StorageServer() *url.URL {
	conf := Global()
	if u, err := url.Parse(conf.StorageServer); err != nil {
		panic(err)
	} else {
		return u
	}
}

var globalLogger zerolog.Logger

func InitGlobalLogger(path string, level zerolog.Level) error {
	var w io.Writer
	if path != "" {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0755)
		if err != nil {
			return err
		}
		if !Production() {
			w = io.MultiWriter(f, os.Stdout)
		} else {
			w = f
		}
	} else {
		w = os.Stdout
	}
	globalLogger = zerolog.New(w).Level(level).With().Timestamp().Logger()
	return nil
}

func GlobalLogger() *zerolog.Logger {
	return &globalLogger
}

func Chain(name string) (conf ChainConfig, ok bool) {
	conf, ok = Global().Chains[name]
	return
}

func RpcContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second) // TODO default timeout is 5 seconds
}

func load() error {
	switch Env() {
	case EnvProduction:
		return yaml.Unmarshal(production, &globalConfig)
	case EnvTest:
		return yaml.Unmarshal(test, &globalConfig)
	default:
		return yaml.Unmarshal(development, &globalConfig)
	}
}

func init() {
	err := load()
	if err != nil {
		panic(err)
	}
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
}
