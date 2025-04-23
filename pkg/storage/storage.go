package storage

import (
	"backend.v3/config"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type LoadedProtocols struct {
	Ids     []string `json:"protocolIds"`
	Timeout int64    `json:"timeout"`

	name       string
	identifier string
}

type StoredProtocol struct {
	Id      string `json:"protocolId"`
	Timeout int64  `json:"timeout,omitempty"`
}

type Token struct {
	Address  string `json:"address"`
	Decimals uint8  `json:"decimals"`
	Symbol   string `json:"symbol,omitempty"`
	Name     string `json:"name,omitempty"`
}

func (t *Token) Blank() bool {
	return t.Address == "" && t.Decimals == 0
}

type Storage interface {
	FetchProtocols(name string, identifier string) ([]*StoredProtocol, error)

	PersistProtocols(name string, identifier string, protocols *LoadedProtocols) error

	FetchToken(address common.Address) (*Token, error)

	PersistToken(t *Token) error
}

type SyncStorage interface {
	Storage

	PersistProtocolsSync(name string, identifier string, protocols *LoadedProtocols) error

	PersistTokenSync(t *Token) error
}

func StorageOfChain(chainId chain.ChainId) Storage {
	if config.GrpcStorage() {
		return grpcStorageInstances.InstanceOf(chainId)
	}
	return serviceStorageInstances.InstanceOf(chainId)
}
