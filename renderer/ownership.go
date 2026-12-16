// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package renderer

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// noChange is the number of a user or a group that os.Chown does not change.
const noChange = -1

func ownerOf(info os.FileInfo) (uid, gid int, err error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0, fmt.Errorf("%s: the file system gives no owner", info.Name())
	}
	return int(stat.Uid), int(stat.Gid), nil
}

// setFileOwnership changes the owner of a file. It does not change a user or a
// group with the number noChange.
func setFileOwnership(path string, uid, gid int) error {
	if uid == noChange && gid == noChange {
		return nil
	}
	return os.Chown(path, uid, gid)
}

// hasOwner reports that the file has the user and the group.
func hasOwner(info os.FileInfo, uid, gid int) bool {
	if uid == noChange && gid == noChange {
		return true
	}
	fileUID, fileGID, err := ownerOf(info)
	return err == nil && (uid == noChange || uid == fileUID) && (gid == noChange || gid == fileGID)
}

// lookupUser gives the number of a user. The text is a name or a number.
func lookupUser(text string) (int, error) {
	if text == "" {
		return noChange, nil
	}
	if id, err := strconv.Atoi(text); err == nil {
		return id, nil
	}
	found, err := user.Lookup(text)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(found.Uid)
}

// lookupGroup gives the number of a group. The text is a name or a number.
func lookupGroup(text string) (int, error) {
	if text == "" {
		return noChange, nil
	}
	if id, err := strconv.Atoi(text); err == nil {
		return id, nil
	}
	found, err := user.LookupGroup(text)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(found.Gid)
}
