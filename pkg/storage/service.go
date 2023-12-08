package storage

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"

	"backend.v3/config"
	"backend.v3/constants/chain"
	"github.com/ethereum/go-ethereum/common"
)

type serviceStorage struct {
	chainId chain.ChainId
	c       *http.Client
	base    *url.URL
}

func (s *serviceStorage) FetchProtocols(name string, identifier string) ([]*StoredProtocol, error) {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-protocol")
	q := u.Query()
	q.Set("name", name)
	q.Set("identifier", identifier)
	u.RawQuery = q.Encode()
	res, err := s.c.Get(u.String()) // TODO timeout
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var p []*StoredProtocol
	err = json.Unmarshal(data, &p)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (s *serviceStorage) PersistProtocols(name string, identifier string, protocols *LoadedProtocols) error {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-protocol")
	q := u.Query()
	q.Set("name", name)
	q.Set("identifier", identifier)
	u.RawQuery = q.Encode()
	data, _ := json.Marshal(protocols)
	_, err := s.c.Post(u.String(), "application/json", bytes.NewReader(data)) // TODO timeout
	return err
}

func (s *serviceStorage) FetchToken(address common.Address) (*Token, error) {
	return nil, nil
}

var serviceStorageInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*serviceStorage, error) {
	transport := &http.Transport{MaxConnsPerHost: 8}
	client := &http.Client{Transport: transport}
	return &serviceStorage{chainId: chainId, c: client, base: config.StorageServer()}, nil
})

func ServiceStorageOfChain(chainId chain.ChainId) Storage {
	return serviceStorageInstances.InstanceOf(chainId)
}
