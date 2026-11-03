//go:build !unix

package workdir

// writable reports nil off Unix (Windows, js/wasm, wasip1, plan9). A probe
// written by name can land in a refused place when a component is swapped for
// a link or junction (issue #1), and the floor must never write where it
// refuses. Windows could be asked through its ACL API (AccessCheck), which
// package syscall does not wrap; that is not done, because nothing here runs
// on Windows to measure it. So an unwritable work_dir is found at the server's
// first write instead of as work_dir_not_writable.
func writable(string) error { return nil }
