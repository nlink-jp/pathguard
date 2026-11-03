//go:build !unix

package workdir

// writable reports nil: outside Unix there is no way in the standard library to
// ask whether a directory takes a new entry without writing one, and a probe
// written by name can land in a refused place when a component is swapped for
// a link or junction (issue #1). The floor must never write where it refuses,
// so here an unwritable work_dir is found at the server's first write instead
// of as work_dir_not_writable.
func writable(string) error { return nil }
