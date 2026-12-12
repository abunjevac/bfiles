package vfs

import (
	"crypto/rand"
	"path"
)

// TempName returns a hidden, unpredictable sibling name for p ending in suffix. Each
// call yields a new name, so concurrent writers never share a temporary file and no
// one can plant a link at the name in advance.
func TempName(p, suffix string) string {
	return path.Join(path.Dir(p), "."+path.Base(p)+"."+rand.Text()[:12]+suffix)
}
