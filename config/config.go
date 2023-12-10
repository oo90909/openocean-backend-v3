package config

import (
	"io"
	"net/url"
	"os"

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

func GetGlobalConfig() *config {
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
	conf := GetGlobalConfig()
	if u, err := url.Parse(conf.StorageServer); err != nil {
		panic(err)
	} else {
		return u
	}
}

func Chain(name string) (conf ChainConfig, ok bool) {
	conf, ok = GetGlobalConfig().Chains[name]
	return
}

func Redis() (host string, password string) {
	conf := GetGlobalConfig()
	host, password = conf.Redis.Host, conf.Redis.Password
	return
}

// func init() {
// 	p, err := filepath.Abs("../../development.yaml") // TODO only for test
// 	if err != nil {
// 		panic(err)
// 	}
// 	err = LoadGlobalConfig(p)
// 	if err != nil {
// 		panic(err)
// 	}
// }
