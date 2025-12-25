package config

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/yaml.v3"
)

type Partitions struct {
	Route    uint8
	SubRoute uint8
}

func (p *Partitions) UnmarshalYAML(value *yaml.Node) error {
	parts := strings.Split(value.Value, ",")
	if len(parts) > 0 {
		part, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		p.Route = min(uint8(part), 100)
	}
	if len(parts) > 1 {
		part, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		p.SubRoute = min(uint8(part), 100)
	}
	return nil
}

type ChainConfig struct {
	WsUrl                  string     `yaml:"websocketUrl"`
	RpcUrl                 string     `yaml:"jsonRpcUrl"`
	CollaborateRpcUrls     []string   `yaml:"collaborateRpcUrls"`
	ExchangeContract       string     `yaml:"exchangeContract"`
	CallerContract         string     `yaml:"callerContract"`
	StateContract          string     `yaml:"stateContract"`
	UseOffchainOracle      bool       `yaml:"useOffchainOracle"`
	OffchainOracleContract string     `yaml:"offchainOracleContract"`
	BlockSpeed             int64      `yaml:"blockSpeedInMillis"`
	PollingInterval        int64      `yaml:"pollingInterval"`
	PollingHeaders         bool       `yaml:"pollingHeaders"`
	Partitions             Partitions `yaml:"partitions"`
	Debug                  bool       `yaml:"debug"`
	ArbitrageContract      string     `yaml:"arbitrageContract"`
}

type config struct {
	Host  string `yaml:"host"`
	Redis struct {
		Host     string `yaml:"host"`
		Password string `yaml:"password"`
	} `yaml:"redis"`
	StorageServer string `yaml:"storageServer"`
	Storage       struct {
		GrpcHost string `yaml:"grpcHost"`
		GrpcPort int    `yaml:"grpcPort"`
		Path     string `yaml:"path"`
	} `yaml:"storage"`
	Log struct {
		Path  string        `yaml:"path"`
		Level zerolog.Level `yaml:"level"`
		Event string        `yaml:"event"`
	} `yaml:"log"`
	Gin struct {
		Log      string `yaml:"log"`
		ErrorLog string `yaml:"errorLog"`
		Disabled bool   `yaml:"disabled"`
	} `yaml:"gin"`
	PidFile      string                 `yaml:"pidFile"`
	TheGraphKey  string                 `yaml:"theGraphKey"`
	BebopWsAuth  string                 `yaml:"bebopWsAuth"`
	BebopApiAuth string                 `yaml:"bebopApiAuth"`
	Profiling    bool                   `yaml:"profiling"`
	Chains       map[string]ChainConfig `yaml:",inline"`
}

const (
	EnvProduction  = "production"
	EnvTest        = "test"
	EnvDevelopment = "development"
)

const (
	TimeFormat = "2006-01-02_15:04:05.000"
)

var globalLogger, eventLogger zerolog.Logger

func initLogger(path string, level zerolog.Level) (logger zerolog.Logger) {
	var w io.Writer
	if path != "" {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
		if err != nil {
			panic(err)
		}
		if Development() {
			w = io.MultiWriter(f, os.Stdout)
		} else {
			w = f
		}
	} else {
		w = os.Stdout
	}
	logger = zerolog.New(w).Level(level).With().Timestamp().Logger()
	return
}

var globalConfig config

func Global() *config {
	return &globalConfig
}

func (conf *config) InitGlobalLogger() {
	globalLogger = initLogger(conf.Log.Path, conf.Log.Level)
}

func (conf *config) InitEventLogger() {
	path := strings.TrimSpace(conf.Log.Event)
	if path != "" {
		eventLogger = initLogger(path, zerolog.InfoLevel)
	} else {
		eventLogger = zerolog.Nop()
	}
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

func Development() bool {
	return Env() == EnvDevelopment
}

func Test() bool {
	return Env() == EnvTest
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

func GrpcStorage() bool {
	return Global().Storage.GrpcHost != ""
}

func GlobalLogger() *zerolog.Logger {
	return &globalLogger
}

func EventLogger() *zerolog.Logger {
	return &eventLogger
}

func GinLog() io.Writer {
	conf := Global()
	if conf.Gin.Disabled {
		return nil
	} else if conf.Gin.Log == "" {
		return gin.DefaultWriter
	}
	gin.DisableConsoleColor()
	f, err := os.OpenFile(conf.Gin.Log, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	if Development() {
		return io.MultiWriter(f, gin.DefaultWriter)
	}
	return f
}

func GinErrorLog() io.Writer {
	conf := Global()
	if conf.Gin.Disabled {
		return nil
	} else if conf.Gin.ErrorLog == "" {
		return gin.DefaultErrorWriter
	}
	f, err := os.OpenFile(conf.Gin.ErrorLog, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	if Development() {
		return io.MultiWriter(f, gin.DefaultErrorWriter)
	}
	return f
}

func PidFile() *os.File {
	conf := Global()
	if conf.PidFile != "" {
		f, err := os.OpenFile(conf.PidFile, os.O_RDWR|os.O_CREATE, 0644)
		if err != nil {
			panic(err)
		}
		return f
	}
	return nil
}

func Chain(name string) (conf ChainConfig, ok bool) {
	conf, ok = Global().Chains[name]
	return
}

func RpcContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}

func TheGraphUrl(id string) string {
	key := Global().TheGraphKey
	if key == "" {
		key = "46d94493a192947117e93d4b5d4fe562"
	}
	return fmt.Sprintf("https://gateway.thegraph.com/api/%s/subgraphs/id/%s", key, id)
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

var master bool
var syncer bool
var chains string

// If running as master node
func Master() bool {
	return Development() || master
}

func Slave() bool {
	return !Master()
}

func Syncer() bool {
	return Master() && syncer
}

func Chains() []string {
	if chains == "" {
		return nil
	}
	return strings.Split(chains, ",")
}

func MaxConnectors() int {
	return 5 // TODO fixed for now
}

func init() {
	err := load()
	if err != nil {
		panic(err)
	}
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.TimeFieldFormat = TimeFormat

	flag.BoolVar(&master, "master", false, "running as master node, `default slave node`")
	flag.BoolVar(&syncer, "syncer", false, "running in syncer mode, only valid for master node")
	flag.StringVar(&chains, "chains", "", "only support specified `chain ids`, otherwise support all chains")
}
