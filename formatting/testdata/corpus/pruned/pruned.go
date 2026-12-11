package pruned

import (
	buf "bufio"
	"bytes"
	"context"
	_ "embed" // challenge formatting with a comment here

	"gopkg.in/yaml.v3"
)

// Keep uses only some of what the template imported.
func Keep() {
	var b bytes.Buffer
	_ = b
	_ = context.TODO
	_, _ = yaml.Marshal(nil)
	_ = buf.NewReader
}
