// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// maxWriteArgs is the maximum number of the optional arguments of writeToFile:
// the flags and the contents.
const maxWriteArgs = 2

// FileWrite is one write of the template function writeToFile. The function
// only adds the write to the result of the template. The caller writes the
// files when the template has all its data.
type FileWrite struct {
	// Path is the file to write.
	Path string

	// Contents is the text to write, without the flags.
	Contents string

	user, group string
	perm        os.FileMode
	appendText  bool
	newline     bool
	keepOnEmpty bool
}

// writeToFile is the template function writeToFile. The optional arguments are
// the flags and then the contents. The function only adds the write to the list.
func (i *funcMapInput) writeToFile(path, username, group, permissions string, args ...string) (string, error) {
	if len(args) == 0 || len(args) > maxWriteArgs {
		return "", fmt.Errorf("writeToFile: wrong number of arguments: %d", len(args))
	}
	perm, err := strconv.ParseUint(permissions, 8, 32)
	if err != nil {
		return "", err
	}
	flags := ""
	if len(args) == maxWriteArgs {
		flags = args[0]
	}
	*i.writes = append(*i.writes, FileWrite{
		Path:        path,
		Contents:    args[len(args)-1],
		user:        username,
		group:       group,
		perm:        os.FileMode(perm),
		appendText:  strings.Contains(flags, "append"),
		newline:     strings.Contains(flags, "newline"),
		keepOnEmpty: strings.Contains(flags, "preserve_on_empty"),
	})
	return "", nil
}

// DigestWrites gives a sum of all the writes. Two lists with the same sum write
// the same text to the same files. The sum contains no secret.
func DigestWrites(writes []FileWrite) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", writes)))
	return hex.EncodeToString(sum[:])
}

// FilesExist reports that each file of the writes exists.
func FilesExist(writes []FileWrite) bool {
	for _, w := range writes {
		if _, err := os.Lstat(w.Path); err != nil {
			return false
		}
	}
	return true
}

// WriteFiles does the writes in their order. It stops at the first error.
func WriteFiles(writes []FileWrite) error {
	for _, w := range writes {
		if err := w.write(); err != nil {
			return fmt.Errorf("writeToFile: %w", err)
		}
	}
	return nil
}

// write writes the text and sets the owner and the mode.
func (w FileWrite) write() (err error) {
	path, err := w.safePath()
	if err != nil {
		return err
	}
	f, keep, err := w.open(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	if !keep {
		text := w.Contents
		if w.newline {
			text += "\n"
		}
		if _, err := f.WriteString(text); err != nil {
			return err
		}
	}

	// Use the open file, not its path. Then the owner and the mode always apply
	// to the file that has the text, also if the path changes.
	if w.user != "" || w.group != "" {
		uid, gid, err := w.owner()
		if err != nil {
			return err
		}
		if err := f.Chown(uid, gid); err != nil {
			return err
		}
	}
	return f.Chmod(w.perm)
}

// safePath makes the directory of the file and gives the clean path. It gives an
// error if the file or its directory is a symbolic link, because a link can
// send the text to a different place. It does not examine the directories above
// that directory. Some systems have links there, for example /var/run.
func (w FileWrite) safePath() (string, error) {
	path := filepath.Clean(w.Path)
	dir := filepath.Dir(path)
	//nolint:gosec // G301: other users must reach a file that has the mode 0644.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", fmt.Errorf("failed to stat directory %q: %w", dir, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("refusing to write through symlinked directory in path %q", w.Path)
	}

	info, err = os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("failed to stat %q: %w", path, err)
	}
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("refusing to write to symlink %q", w.Path)
	}
	return path, nil
}

// open opens the file. It reports keep when the flag preserve_on_empty applies:
// the new text is empty and the file has contents (VAULT-38287). The flag
// O_NOFOLLOW gives an error if a link replaced the file after safePath.
func (w FileWrite) open(path string) (f *os.File, keep bool, err error) {
	if w.keepOnEmpty && w.Contents == "" {
		info, statErr := os.Lstat(path)
		keep = statErr == nil && info.Size() > 0
	}
	flags := os.O_RDWR | os.O_CREATE | openNoFollow
	switch {
	case w.appendText:
		flags |= os.O_APPEND
	case !keep:
		flags |= os.O_TRUNC
	}
	//nolint:gosec // G304: the template gives the path. That is the purpose of writeToFile.
	f, err = os.OpenFile(path, flags, w.perm)
	return f, keep, err
}

// owner gives the numbers of the user and the group. An empty name gives the
// user and the group of the process.
func (w FileWrite) owner() (uid, gid int, err error) {
	uid, gid = os.Getuid(), os.Getgid()
	if w.user != "" {
		id := w.user
		if u, lookupErr := user.Lookup(w.user); lookupErr == nil {
			id = u.Uid
		}
		if uid, err = strconv.Atoi(id); err != nil {
			return 0, 0, fmt.Errorf("unknown user %q", w.user)
		}
	}
	if w.group != "" {
		id := w.group
		if g, lookupErr := user.LookupGroup(w.group); lookupErr == nil {
			id = g.Gid
		}
		if gid, err = strconv.Atoi(id); err != nil {
			return 0, 0, fmt.Errorf("unknown group %q", w.group)
		}
	}
	return uid, gid, nil
}
