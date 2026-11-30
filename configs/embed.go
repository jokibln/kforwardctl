// Package configs embeds the example configuration shipped with kforwardctl.
package configs

import _ "embed" // required for go:embed

// Example is the annotated example configuration file.
//
//go:embed kforwardctl.example.yaml
var Example []byte
