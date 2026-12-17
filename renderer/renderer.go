// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

// Package renderer writes the results of templates to files.
package renderer

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/infrashift/miso-template/logging"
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
	ErrNoParentDir = errors.New("parent directory is missing") // semscope: allow(NASA-P10-06) a sentinel error

	// ErrMissingDest is the error returned with the destination is empty.
	ErrMissingDest = errors.New("missing destination") // semscope: allow(NASA-P10-06) a sentinel error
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

	// Logger gets the warnings of the render. A nil logger writes no record.
	Logger *slog.Logger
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

// Renderer writes the result of a template. Render is the default. A program
// that contains this package can use its own function.
type Renderer func(*RenderInput) (*RenderResult, error) // semscope: allow(NASA-P10-09) OpenRonin sets its own function

// Render writes the contents to the file, if the file does not have the correct
// contents, owner and mode. Other programs see the old file or the new file, but
// never a part of a file.
func Render(i *RenderInput) (*RenderResult, error) {
	uid, err := lookupUser(i.User)
	if err != nil {
		return nil, fmt.Errorf("failed looking up user: %w", err)
	}
	gid, err := lookupGroup(i.Group)
	if err != nil {
		return nil, fmt.Errorf("failed looking up group: %w", err)
	}
	correct, err := isCorrect(i, uid, gid)
	if err != nil {
		return nil, fmt.Errorf("failed reading file: %w", err)
	}

	switch {
	case correct:
	case i.Dry:
		if _, err := fmt.Fprintf(i.DryStream, "> %s\n%s", i.Path, i.Contents); err != nil {
			return nil, err
		}
	default:
		if err := atomicWrite(i, uid, gid); err != nil {
			return nil, fmt.Errorf("failed writing file: %w", err)
		}
	}
	return &RenderResult{DidRender: !correct, WouldRender: true, Contents: i.Contents}, nil
}

// isCorrect reports that the file exists with the contents, the owner and the
// mode of the input.
func isCorrect(i *RenderInput, uid, gid int) (bool, error) {
	info, err := os.Stat(i.Path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	existing, err := os.ReadFile(i.Path)
	if err != nil {
		return false, err
	}
	sameMode := i.Perms == 0 || info.Mode().Perm() == i.Perms.Perm()
	return sameMode && hasOwner(info, uid, gid) && bytes.Equal(existing, i.Contents), nil
}

// AtomicWrite writes the contents to a temporary file and then gives that file
// the name of the destination. So the destination is always a complete file. It
// writes no log. For a log, use Render with RenderInput.Logger.
//
// With createDestDirs, the function makes the directory of the destination with
// the mode 0755. For a different mode, make the directory first.
//
// If the destination exists and perms is zero, the new file has the mode of the
// old file. If the destination does not exist and perms is zero, the new file has
// the mode DefaultFilePerms.
func AtomicWrite(path string, createDestDirs bool, contents []byte, perms os.FileMode, backup bool) error {
	return atomicWrite(&RenderInput{
		Path:           path,
		CreateDestDirs: createDestDirs,
		Contents:       contents,
		Perms:          perms,
		Backup:         backup,
	}, noChange, noChange)
}

// atomicWrite is AtomicWrite with an owner. The number noChange keeps the user or the group. The file gets its owner and its mode first, and then its
// final name. So a different user cannot read it for a short time.
func atomicWrite(i *RenderInput, uid, gid int) error {
	if i.Path == "" {
		return ErrMissingDest
	}
	logger := logging.OrDiscard(i.Logger).With("component", "renderer")
	parent := filepath.Dir(i.Path)
	if err := ensureParent(parent, i.CreateDestDirs); err != nil {
		return err
	}
	name, err := writeTemp(parent, i.Contents)
	if name != "" {
		// After the rename, the temporary file does not exist.
		defer func() {
			if rmErr := os.Remove(name); rmErr != nil && !os.IsNotExist(rmErr) {
				logger.Warn("could not remove the temporary file", "path", name, "error", rmErr)
			}
		}()
	}
	if err != nil {
		return err
	}

	perms, err := preserveOrDefault(i, name, logger)
	if err != nil {
		return err
	}
	if err := setFileOwnership(name, uid, gid); err != nil {
		return fmt.Errorf("failed setting file ownership: %w", err)
	}
	if err := os.Chmod(name, perms); err != nil {
		return err
	}
	if i.Backup {
		makeBackup(i.Path, logger)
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
	defer func() { err = errors.Join(err, f.Close()) }()
	if _, err := f.Write(contents); err != nil {
		return f.Name(), err
	}
	return f.Name(), f.Sync()
}

// preserveOrDefault gives the mode of the new file. If the destination exists,
// the temporary file also gets the owner of the destination.
func preserveOrDefault(i *RenderInput, temp string, logger *slog.Logger) (os.FileMode, error) {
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
	oldUID, oldGID, err := ownerOf(current)
	if err == nil {
		err = os.Chown(temp, oldUID, oldGID)
	}
	if err != nil {
		logger.Warn("could not keep the owner of the file", "path", i.Path, "error", err)
	}
	if perms == 0 {
		perms = current.Mode()
	}
	return perms, nil
}

// makeBackup makes a link to the current file, so the backup has the same mode.
// A failure does not stop the render.
func makeBackup(path string, logger *slog.Logger) {
	bak, old := path+".bak", path+".old.bak"
	if err := os.Rename(bak, old); err != nil && !os.IsNotExist(err) {
		logger.Warn("could not move the backup", "path", bak, "error", err)
	}
	if err := os.Link(path, bak); err != nil {
		logger.Warn("could not make a backup", "path", path, "error", err)
		return
	}
	if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
		logger.Warn("could not remove the old backup", "path", old, "error", err)
	}
}
