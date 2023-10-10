package config

import (
	"io"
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
	Chains map[string]ChainConfig `yaml:",inline"`
}

var (
	globalConfig config
)

func GetGlobalConfig() *config {
	return &globalConfig
}

func LoadGlobalConfig(location string) error {
	if f, err := os.Open(location); err != nil {
		return err
	} else if data, err := io.ReadAll(f); err != nil {
		return err
	} else {
		return yaml.Unmarshal(data, &globalConfig)
	}
}
