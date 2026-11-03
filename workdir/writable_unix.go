//go:build unix

package workdir

import "syscall"

// W_OK and X_OK, which POSIX fixes and package syscall does not export.
const (
	accessWrite  = 0x2
	accessSearch = 0x1
)

// writable reports whether this process may create an entry in dir: write and
// search permission, asked of the kernel with access(2).
//
// It writes nothing, on purpose. It used to create a probe file and remove it,
// both by name, after the directory had been judged by name: a component
// swapped for a link in between put the probe inside a refused place — left
// there, or created and removed again without a trace (issue #1). The floor
// must never write where it refuses. access(2) answers for the real user ID,
// which is the server's own; no server is set-user-ID. It asks permission, not
// the operation: a sandbox rule that denies only creating files
// (file-write-create) passes it, and the server's first write is refused
// instead (measured 2026-11-04). The runtimes' lanes deny file-write*, which
// access(2) does see.
func writable(dir string) error {
	return syscall.Access(dir, accessWrite|accessSearch)
}
