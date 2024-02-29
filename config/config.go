package config

import (
	"context"
	"net/url"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type ChainConfig struct {
	WsUrl                  string `yaml:"websocketUrl"`
	RpcUrl                 string `yaml:"jsonRpcUrl"`
	ExchangeContract       string `yaml:"exchangeContract"`
	CallerContract         string `yaml:"callerContract"`
	StateContract          string `yaml:"stateContract"`
	UseOffchainOracle      bool   `yaml:"useOffchainOracle"`
	OffchainOracleContract string `yaml:"offchainOracleContract"`
	Debug                  bool   `yaml:"debug"`
}

type config struct {
	Mysql struct {
		Host     string `yaml:"host"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Database string `yaml:"database"`
	} `yaml:"mysql"`
	Redis struct {
		Host     string `yaml:"host"`
		Password string `yaml:"password"`
	} `yaml:"redis"`
	StorageServer string                 `yaml:"storageServer"`
	Chains        map[string]ChainConfig `yaml:",inline"`
}

const (
	EnvProduction  = "production"
	EnvTest        = "test"
	EnvDevelopment = "development"
)

var (
	globalConfig config
)

func global() *config {
	return &globalConfig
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

func StorageServer() *url.URL {
	conf := global()
	if u, err := url.Parse(conf.StorageServer); err != nil {
		panic(err)
	} else {
		return u
	}
}

func Chain(name string) (conf ChainConfig, ok bool) {
	conf, ok = global().Chains[name]
	return
}

func Redis() (host string, password string) {
	conf := global()
	host, password = conf.Redis.Host, conf.Redis.Password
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
}
