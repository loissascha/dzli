//go:build unix

package workshop

import "os"

func createLink(target, link string) error { return os.Symlink(target, link) }
