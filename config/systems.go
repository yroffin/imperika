package config

import _ "embed"

// Systems is all those that the ark can go to, unless SYSTEMS_FILE names another file (ADR 0038).
//
//go:embed systems.yaml
var Systems []byte
