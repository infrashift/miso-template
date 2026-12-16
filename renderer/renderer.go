// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package renderer

import (
	"bytes"
	stderrors "errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

const (
	// DefaultFilePerms is the mode of a new file when the configuration does not
	// give a mode. A rendered file can contain secrets, so only its owner can
	// read it.
	DefaultFilePerms = 0o600
)

var (
	// ErrNoParentDir is the error returned with the parent directory is missing
	// and the user disabled it.
	ErrNoParentDir = errors.New("parent directory is missing")

	// ErrMissingDest is the error returned with the destination is empty.
	ErrMissingDest = errors.New("missing destination")
)

// RenderInput is used as input to the render function.
type RenderInput struct {
	Backup         bool
	Contents       []byte
	CreateDestDirs bool
	Dry            bool
	DryStream      io.Writer
	Path           string
	Perms          os.FileMode
	User, Group    string
}

// RenderResult is returned and stored. It contains the status of the render
// operation.
type RenderResult struct {
	// DidRender indicates if the template rendered to disk. This will be false in
	// the event of an error, but it will also be false in dry mode or when the
	// template on disk matches the new result.
	DidRender bool

	// WouldRender indicates if the template would have rendered to disk. This
	// will return false in the event of an error, but will return true in dry
	// mode or when the template on disk matches the new result.
	WouldRender bool

	// Contents are the actual contents of the resulting template from the render
	// operation.
	Contents []byte
}

type Renderer func(*RenderInput) (*RenderResult, error)

// Render atomically renders a file contents to disk, returning a result of
// whether it would have rendered and actually did render.
func Render(i *RenderInput) (*RenderResult, error) {
	existing, err := os.ReadFile(i.Path)
	fileExists := !os.IsNotExist(err)
	if err != nil && fileExists {
		return nil, errors.Wrap(err, "failed reading file")
	}

	uid, err := lookupUser(i.User)
	if err != nil {
		return nil, errors.Wrap(err, "failed looking up user")
	}
	gid, err := lookupGroup(i.Group)
	if err != nil {
		return nil, errors.Wrap(err, "failed looking up group")
	}

	var chownNeeded bool

	if fileExists {
		chownNeeded, err = isChownNeeded(i.Path, uid, gid)
		if err != nil {
			log.Printf("[WARN] (runner) could not determine existing output file's permissions")
			chownNeeded = true
		}
	}

	if bytes.Equal(existing, i.Contents) && fileExists && !chownNeeded {
		return &RenderResult{
			DidRender:   false,
			WouldRender: true,
			Contents:    existing,
		}, nil
	}

	if i.Dry {
		fmt.Fprintf(i.DryStream, "> %s\n%s", i.Path, i.Contents)
	} else {
		if err := atomicWrite(i, uid, gid); err != nil {
			return nil, errors.Wrap(err, "failed writing file")
		}
	}

	return &RenderResult{
		DidRender:   true,
		WouldRender: true,
		Contents:    i.Contents,
	}, nil
}

// AtomicWrite accepts a destination path and the template contents. It writes
// the template contents to a TempFile on disk, returning if any errors occur.
//
// If the parent destination directory does not exist, it will be created
// automatically with permissions 0755. To use a different permission, create
// the directory first or use `chmod` in a Command.
//
// If the destination exists and perms is zero, the new file has the mode of the
// old file. If the destination does not exist and perms is zero, the new file has
// the mode DefaultFilePerms.
//
// If no errors occur, the Tempfile is "renamed" (moved) to the destination
// path.
//
// Please note that this is only atomic on POSIX systems. It is not atomic on
// Windows and it is impossible to rename atomically on Windows. For more on
// this see: https://github.com/golang/go/issues/22397#issuecomment-498856679
func AtomicWrite(path string, createDestDirs bool, contents []byte, perms os.FileMode, backup bool) error {
	return atomicWrite(&RenderInput{
		Path:           path,
		CreateDestDirs: createDestDirs,
		Contents:       contents,
		Perms:          perms,
		Backup:         backup,
	}, -1, -1)
}

// atomicWrite is AtomicWrite with an owner. The number -1 does not change the
// user or the group. The file gets its owner and its mode first, and then its
// final name. So a different user cannot read it for a short time.
func atomicWrite(i *RenderInput, uid, gid int) error {
	if i.Path == "" {
		return ErrMissingDest
	}
	parent := filepath.Dir(i.Path)
	if err := ensureParent(parent, i.CreateDestDirs); err != nil {
		return err
	}
	name, err := writeTemp(parent, i.Contents)
	if name != "" {
		// After the rename, the temporary file does not exist.
		defer func() {
			if rmErr := os.Remove(name); rmErr != nil && !os.IsNotExist(rmErr) {
				log.Printf("[WARN] (runner) could not remove %q: %v", name, rmErr)
			}
		}()
	}
	if err != nil {
		return err
	}

	perms, err := preserveOrDefault(i, name)
	if err != nil {
		return err
	}
	if err := setFileOwnership(name, uid, gid); err != nil {
		return errors.Wrap(err, "failed setting file ownership")
	}
	if err := os.Chmod(name, perms); err != nil {
		return err
	}
	if i.Backup {
		makeBackup(i.Path)
	}
	return os.Rename(name, i.Path)
}

// ensureParent makes sure that the directory of the destination exists.
func ensureParent(parent string, create bool) error {
	_, err := os.Stat(parent)
	if !os.IsNotExist(err) {
		return nil
	}
	if !create {
		return ErrNoParentDir
	}
	//nolint:gosec // G301: other users must reach a file that has the mode 0644.
	return os.MkdirAll(parent, 0o755)
}

// writeTemp writes the contents to a new file in the directory. Only the owner
// of the process can read the file. The name is empty when there is no file.
func writeTemp(dir string, contents []byte) (name string, err error) {
	f, err := os.CreateTemp(dir, "")
	if err != nil {
		return "", err
	}
	defer func() { err = stderrors.Join(err, f.Close()) }()
	if _, err := f.Write(contents); err != nil {
		return f.Name(), err
	}
	return f.Name(), f.Sync()
}

// preserveOrDefault gives the mode of the new file. If the destination exists,
// the temporary file also gets the owner of the destination.
func preserveOrDefault(i *RenderInput, temp string) (os.FileMode, error) {
	perms := i.Perms
	current, err := os.Stat(i.Path)
	switch {
	case os.IsNotExist(err):
		if perms == 0 {
			perms = DefaultFilePerms
		}
		return perms, nil
	case err != nil:
		return 0, err
	}
	if err := preserveFilePermissions(temp, current); err != nil {
		log.Printf("[WARN] (runner) could not preserve file permissions for %q: %v", temp, err)
	}
	if perms == 0 {
		perms = current.Mode()
	}
	return perms, nil
}

// makeBackup makes a link to the current file, so the backup has the same mode.
// A failure does not stop the render.
func makeBackup(path string) {
	bak, old := path+".bak", path+".old.bak"
	if err := os.Rename(bak, old); err != nil && !os.IsNotExist(err) {
		log.Printf("[WARN] (runner) could not move the backup %q: %v", bak, err)
	}
	if err := os.Link(path, bak); err != nil {
		log.Printf("[WARN] (runner) could not backup %q: %v", path, err)
		return
	}
	if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
		log.Printf("[WARN] (runner) could not remove the old backup %q: %v", old, err)
	}
}

// intPtr returns a pointer to the given int.
func intPtr(i int) *int {
	return &i
}
