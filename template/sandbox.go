// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// resolveInSandbox follows the links in the path of a file. It gives the
// sandbox without links and the path relative to it. It gives an error when the
// file does not exist or is outside of the sandbox. Without a sandbox, it only
// cleans the path.
func resolveInSandbox(sandbox, path string) (root, rel string, err error) {
	if sandbox == "" {
		return "", filepath.Clean(path), nil
	}
	root, err = filepath.EvalSymlinks(filepath.Clean(sandbox))
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve sandbox path: %w", err)
	}
	target, err := filepath.EvalSymlinks(filepath.Clean(path))
	if err != nil {
		return "", "", fmt.Errorf("failed to resolve target path: %w", err)
	}
	rel, err = filepath.Rel(root, target)
	if err != nil {
		return "", "", fmt.Errorf("failed to get relative path: %w", err)
	}
	if !filepath.IsLocal(rel) {
		return "", "", outsideError(path)
	}
	return root, rel, nil
}

// relativeToSandbox gives the path relative to the sandbox. The file does not
// have to exist, so the function does not follow the links in the path. The path
// can start with the sandbox or with the target of a link to the sandbox.
func relativeToSandbox(sandbox, path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(filepath.Clean(sandbox))
	if err != nil {
		return "", fmt.Errorf("failed to resolve sandbox path: %w", err)
	}
	for _, root := range []string{sandbox, resolved} {
		rel, err := filepath.Rel(root, path)
		if err == nil && rel != "." && filepath.IsLocal(rel) {
			return rel, nil
		}
	}
	return "", outsideError(path)
}

func outsideError(path string) error {
	return fmt.Errorf("'%s' is outside of sandbox", path)
}

// fileSystem is the set of the functions that write a file. An os.Root has
// them, and it gives an error when a link goes out of its directory.
type fileSystem interface {
	Lstat(name string) (os.FileInfo, error)
	MkdirAll(name string, perm os.FileMode) error
	OpenFile(name string, flag int, perm os.FileMode) (*os.File, error)
	Close() error
}

// openFileSystem gives the files in the sandbox. Without a sandbox, it gives
// all the files of the computer.
func openFileSystem(sandbox string) (fileSystem, error) {
	if sandbox == "" {
		return allFiles{}, nil
	}
	root, err := os.OpenRoot(sandbox)
	if err != nil {
		return nil, errors.Join(errors.New("failed to open the sandbox"), err)
	}
	return root, nil
}

// allFiles is the file system without a sandbox.
type allFiles struct{}

func (allFiles) Lstat(name string) (os.FileInfo, error)       { return os.Lstat(name) }
func (allFiles) MkdirAll(name string, perm os.FileMode) error { return os.MkdirAll(name, perm) }
func (allFiles) Close() error                                 { return nil }

func (allFiles) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	//nolint:gosec // G304: the template gives the path. That is the purpose of writeToFile.
	return os.OpenFile(name, flag, perm)
}
