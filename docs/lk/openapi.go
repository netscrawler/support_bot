// Package openapi embeds the OpenAPI spec (go:embed cannot reach above the package dir).
package openapi

import _ "embed"

//go:embed openapi.yaml
var Spec []byte
