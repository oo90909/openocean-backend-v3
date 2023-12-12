package config

import (
	"context"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type ChainConfigV2 struct {
	ExchangeContract         string `yaml:"exchangeContract"`
	CallerContract           string `yaml:"callerContract"`
	StateContract            string `yaml:"stateContract"`
	UseOffchainOracle        bool   `yaml:"useOffchainOracle"`
	Debug                    bool   `yaml:"debug"`
	EnableSlippageCollection bool   `yaml:"enableSlippageCollection"`
}

type ChainConfig struct {
	WsUrl                  string        `yaml:"websocketUrl"`
	RpcUrl                 string        `yaml:"jsonRpcUrl"`
	OffchainOracleContract string        `yaml:"offchainOracleContract"`
	V2                     ChainConfigV2 `yaml:"v2"`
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

var (
	globalConfig config
)

func global() *config {
	return &globalConfig
}

func Load(location string) error {
	if f, err := os.Open(location); err != nil {
		return err
	} else if data, err := io.ReadAll(f); err != nil {
		return err
	} else {
		return yaml.Unmarshal(data, &globalConfig)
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

func init() {
	p, err := filepath.Abs("../../development.yaml") // TODO only for test
	if err != nil {
		panic(err)
	}
	err = Load(p)
	if err != nil {
		panic(err)
	}
}
