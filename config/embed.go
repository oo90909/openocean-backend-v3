package config

import _ "embed"

//go:embed development.yaml
var development []byte

//go:embed test.yaml
var test []byte

//go:embed production.yaml
var production []byte
