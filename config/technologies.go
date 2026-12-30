// Package config holds the files that say how the game is played, put in the binary.
package config

import _ "embed"

// Technologies is all that the ark can make and learn, unless TECHNOLOGIES_FILE names another file (ADR 0036).
//
//go:embed technologies.yaml
var Technologies []byte
