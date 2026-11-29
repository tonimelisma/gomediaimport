//go:build darwin

package main

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func listMountedRemovableVolumes() ([]mountedRemovableVolume, error) {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return nil, fmt.Errorf("failed to list mounted filesystems: %w", err)
	}
	stats := make([]unix.Statfs_t, n)
	n, err = unix.Getfsstat(stats, unix.MNT_NOWAIT)
	if err != nil {
		return nil, fmt.Errorf("failed to list mounted filesystems: %w", err)
	}

	var volumes []mountedRemovableVolume
	for _, stat := range stats[:n] {
		mountPath := nullTerminatedBytesToString(stat.Mntonname[:])
		if mountPath == "" {
			continue
		}
		mountedFrom := nullTerminatedBytesToString(stat.Mntfromname[:])
		if !darwinIsRemovableVolumeCandidate(mountPath, mountedFrom, stat.Flags) {
			continue
		}
		label, err := darwinVolumeLabel(mountPath)
		if err != nil || label == "" {
			label = filepath.Base(mountPath)
		}
		volumes = append(volumes, mountedRemovableVolume{
			Label:     label,
			MountPath: mountPath,
		})
	}
	return volumes, nil
}

func darwinIsRemovableVolumeCandidate(mountPath, mountedFrom string, flags uint32) bool {
	if flags&uint32(unix.MNT_REMOVABLE) != 0 {
		return true
	}

	// Some SD cards mounted through macOS File Provider/File System Kit report
	// as local /dev/disk* volumes without MNT_REMOVABLE.
	return flags&uint32(unix.MNT_LOCAL) != 0 &&
		filepath.Dir(filepath.Clean(mountPath)) == "/Volumes" &&
		strings.HasPrefix(mountedFrom, "/dev/disk")
}

func darwinVolumeLabel(mountPath string) (string, error) {
	attrList := unix.Attrlist{
		Bitmapcount: unix.ATTR_BIT_MAP_COUNT,
		Volattr:     unix.ATTR_VOL_INFO | unix.ATTR_VOL_NAME,
	}
	buf := make([]byte, 4096)
	if err := getattrlist(mountPath, &attrList, buf); err != nil {
		return "", err
	}
	if len(buf) < 12 {
		return "", fmt.Errorf("getattrlist buffer too small")
	}

	refStart := 4
	dataOffset := int(int32(binary.LittleEndian.Uint32(buf[refStart : refStart+4])))
	dataLength := int(binary.LittleEndian.Uint32(buf[refStart+4 : refStart+8]))
	if dataLength <= 0 {
		return "", fmt.Errorf("volume label is empty")
	}

	start := refStart + dataOffset
	end := start + dataLength
	if start < 0 || end > len(buf) {
		start = dataOffset
		end = start + dataLength
	}
	if start < 0 || end > len(buf) || start >= end {
		return "", fmt.Errorf("invalid volume label reference")
	}

	return strings.TrimRight(string(buf[start:end]), "\x00"), nil
}

func nullTerminatedBytesToString(buf []byte) string {
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}
