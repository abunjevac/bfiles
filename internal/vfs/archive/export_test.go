package archive

import "github.com/mholt/archives"

// SetWriter replaces the archive writer, so tests can make a commit fail.
func SetWriter(a *FS, w archives.ArchiverAsync) {
	a.writer = w
}
