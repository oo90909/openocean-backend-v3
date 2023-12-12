package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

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
	res, err := s.c.Get(u.String())
	if err != nil {
		fmt.Println(err)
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
	_, err := s.c.Post(u.String(), "application/json", bytes.NewReader(data))
	return err
}

func (s *serviceStorage) FetchToken(address common.Address) (*Token, error) {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-token")
	q := u.Query()
	q.Set("address", address.Hex())
	u.RawQuery = q.Encode()
	res, err := s.c.Get(u.String())
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var t Token
	err = json.Unmarshal(data, &t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *serviceStorage) PersistToken(t *Token) error {
	u := s.base.JoinPath("internal", "v2", s.chainId.String(), "stored-token")
	data, _ := json.Marshal(t)
	_, err := s.c.Post(u.String(), "application/json", bytes.NewReader(data))
	return err
}

var serviceStorageInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*serviceStorage, error) {
	transport := &http.Transport{
		MaxConnsPerHost:     64,
		MaxIdleConnsPerHost: 32,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   500 * time.Millisecond,
	}
	return &serviceStorage{chainId: chainId, c: client, base: config.StorageServer()}, nil
})

func ServiceStorageOfChain(chainId chain.ChainId) Storage {
	return serviceStorageInstances.InstanceOf(chainId)
}
