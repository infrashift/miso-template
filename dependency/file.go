// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"
)

// FileQuerySleepTime is the time between two examinations of a file.
const FileQuerySleepTime = 2 * time.Second

// FileQuery represents a local file dependency.
type FileQuery struct {
	stopCh chan struct{}

	// sandbox is the directory that contains the file. The query cannot read a
	// file outside of it, also when a link replaces a part of the path. An empty
	// text permits each file.
	sandbox string

	// path is the file. With a sandbox, it is relative to the sandbox.
	path string
	stat os.FileInfo

	// interval is the time between two examinations of the file.
	interval time.Duration
}

// NewFileQuery creates a file dependency from the given path.
func NewFileQuery(s string) (*FileQuery, error) {
	return NewSandboxFileQuery("", s)
}

// NewSandboxFileQuery creates a file dependency from a path that is relative to
// the directory sandbox. The query cannot read a file outside of the sandbox.
func NewSandboxFileQuery(sandbox, path string) (*FileQuery, error) {
	if path == "" {
		return nil, fmt.Errorf("file: invalid format: %q", path)
	}
	return &FileQuery{
		stopCh:   make(chan struct{}, 1),
		sandbox:  sandbox,
		path:     path,
		interval: FileQuerySleepTime,
	}, nil
}

// statFile gives the data about the file, but not its contents.
func (d *FileQuery) statFile() (info os.FileInfo, err error) {
	if d.sandbox == "" {
		return os.Stat(d.path)
	}
	root, err := os.OpenRoot(d.sandbox)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.Stat(d.path)
}

// readFile gives the contents of the file.
func (d *FileQuery) readFile() (contents []byte, err error) {
	if d.sandbox == "" {
		return os.ReadFile(d.path)
	}
	root, err := os.OpenRoot(d.sandbox)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return root.ReadFile(d.path)
}

// Fetch retrieves this dependency and returns the result or any errors that
// occur in the process.
func (d *FileQuery) Fetch(_ *ClientSet, _ *QueryOptions) (any, *ResponseMetadata, error) {
	log.Printf("[TRACE] %s: READ %s", d, d.path)

	data, err := d.nextContents()
	switch {
	case errors.Is(err, ErrStopped):
		log.Printf("[TRACE] %s: stopped", d)
		return "", nil, ErrStopped
	case err != nil:
		return "", nil, fmt.Errorf("%s: %w", d, err)
	}
	log.Printf("[TRACE] %s: reported change", d)
	return respWithMetadata(string(data))
}

// CanShare returns a boolean if this dependency is shareable.
func (d *FileQuery) CanShare() bool {
	return false
}

// Stop halts the dependency's fetch function.
func (d *FileQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *FileQuery) String() string {
	if d.sandbox != "" {
		return fmt.Sprintf("file(%s in %s)", d.path, d.sandbox)
	}
	return fmt.Sprintf("file(%s)", d.path)
}

// Type returns the type of this dependency.
func (d *FileQuery) Type() Type {
	return TypeLocal
}

// nextContents waits for a change and gives the new contents of the file.
func (d *FileQuery) nextContents() ([]byte, error) {
	info, err := d.waitForChange()
	if err != nil {
		return nil, err
	}
	data, err := d.readFile()
	if err != nil {
		return nil, err
	}
	d.stat = info
	return data, nil
}

// waitForChange waits until the file is different from the last fetch. The first
// fetch does not wait. After a stop, it gives ErrStopped.
func (d *FileQuery) waitForChange() (os.FileInfo, error) {
	for wait := time.Duration(0); !d.stopped(wait); wait = d.interval {
		info, err := d.statFile()
		if err != nil {
			return nil, err
		}
		if d.stat == nil {
			return info, nil
		}
		if !isChanged(d.stat, info) {
			continue
		}
		// A write can first make the file empty and then add the new contents. So
		// wait a moment and examine the file again.
		if d.stopped(min(d.interval, FileQuerySleepTime)) {
			return nil, ErrStopped
		}
		if later, err := d.statFile(); err == nil {
			info = later
		}
		return info, nil
	}
	return nil, ErrStopped
}

// stopped waits for the duration, or until a call of Stop. It reports the stop.
func (d *FileQuery) stopped(wait time.Duration) bool {
	if pause(d.stopCh, wait) != nil {
		return true
	}
	// With no time to wait, the two channels can be ready. The stop has priority.
	select {
	case <-d.stopCh:
		return true
	default:
		return false
	}
}

func isChanged(before, after os.FileInfo) bool {
	return before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime())
}
