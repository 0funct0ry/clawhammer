// Package schema embeds the generated Pipeline JSON Schema. Regenerate with `make schema`.
package schema

import _ "embed"

//go:embed pipeline-v1.json
var JSON []byte
