package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/cespare/xxhash/v2"
)

type sourceArtifactKind string

const (
	sourceArtifactTrash         sourceArtifactKind = "system trash"
	sourceArtifactSonyThumbnail sourceArtifactKind = "Sony thumbnail directory"
	sourceArtifactSonyXML       sourceArtifactKind = "Sony XML companion"
	sourceArtifactAppleDouble   sourceArtifactKind = "AppleDouble file"
)

type sourceCleanupTarget struct {
	Path string
	Kind sourceArtifactKind
}

type enumerationResult struct {
	Files          []FileInfo
	CleanupTargets []sourceCleanupTarget
}

// enumerateFiles scans the source directory and separates importable media from
// source artifacts that may be cleaned after a successful import.
func enumerateFiles(sourceDir string, cfg config) (enumerationResult, error) {
	var result enumerationResult
	cleanupPaths := make(map[string]struct{})
	addCleanupTarget := func(path string, kind sourceArtifactKind) {
		if _, exists := cleanupPaths[path]; exists {
			return
		}
		cleanupPaths[path] = struct{}{}
		result.CleanupTargets = append(result.CleanupTargets, sourceCleanupTarget{Path: path, Kind: kind})
	}

	// Check if the source directory exists
	_, err := os.Stat(sourceDir)
	if err != nil {
		if os.IsNotExist(err) {
			return enumerationResult{}, fmt.Errorf("source directory does not exist: %w", err)
		}
		return enumerationResult{}, fmt.Errorf("error accessing source directory: %w", err)
	}

	// Walk through the directory
	err = filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsPermission(err) {
				fmt.Fprintf(os.Stderr, "Warning: Permission denied accessing %s, skipping\n", path)
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return fmt.Errorf("error accessing path %q: %w", path, err)
		}

		// Skip symlinks
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return fmt.Errorf("getting relative path for %q: %w", path, err)
		}

		// Trash is classified before camera-specific artifacts so anything moved
		// into trash can never be mistaken for live media.
		if d.IsDir() && isTopLevelTrashDir(relPath) {
			addCleanupTarget(path, sourceArtifactTrash)
			return filepath.SkipDir
		}

		if d.IsDir() && isSonyThumbnailDir(relPath) {
			addCleanupTarget(path, sourceArtifactSonyThumbnail)
			return filepath.SkipDir
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		if strings.HasPrefix(d.Name(), "._") {
			addCleanupTarget(path, sourceArtifactAppleDouble)
			return nil
		}

		if isSonyClipXML(relPath) {
			addCleanupTarget(path, sourceArtifactSonyXML)
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("error getting info for %q: %w", path, err)
		}

		// Create FileInfo struct for each file
		fileInfo := FileInfo{
			SourceName:       info.Name(),
			SourceDir:        filepath.Dir(path),
			Size:             info.Size(),
			CreationDateTime: info.ModTime(), // Using ModTime as default CreationDateTime
		}

		// Get media type information
		category, fileType := getMediaTypeInfo(fileInfo)
		if category == "" {
			// Check if it's a sidecar file
			ext := strings.ToLower(filepath.Ext(info.Name()))
			if ext != "" {
				ext = ext[1:] // Remove leading dot
			}
			if isSidecarExtension(ext) {
				action := getSidecarAction(ext, cfg.Sidecars, cfg.SidecarDefault)
				if action == SidecarIgnore {
					return nil
				}
				fileInfo.MediaCategory = Sidecar
				result.Files = append(result.Files, fileInfo)
				return nil
			}
			// Skip non-media, non-sidecar files
			return nil
		}

		fileInfo.MediaCategory = category
		fileInfo.FileType = fileType

		// Extract creation date and time from metadata
		extractedMetadata, err := extractMetadata(fileInfo)
		if err == nil {
			fileInfo.CreationDateTime = extractedMetadata.CreationDateTime
			fileInfo.VideoMetadata = extractedMetadata.VideoMetadata
		} else if cfg.Verbose {
			fmt.Printf("Using modification time for %s: %v\n", path, err)
		}

		result.Files = append(result.Files, fileInfo)
		return nil
	})

	if err != nil {
		return enumerationResult{}, fmt.Errorf("error walking the path %s: %w", sourceDir, err)
	}

	sort.Slice(result.CleanupTargets, func(i, j int) bool {
		return result.CleanupTargets[i].Path < result.CleanupTargets[j].Path
	})
	return result, nil
}

func relativePathComponents(path string) []string {
	cleaned := filepath.Clean(path)
	if cleaned == "." {
		return nil
	}
	return strings.Split(filepath.ToSlash(cleaned), "/")
}

func equalFoldComponents(actual []string, expected ...string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		if !strings.EqualFold(actual[i], expected[i]) {
			return false
		}
	}
	return true
}

func isTopLevelTrashDir(relPath string) bool {
	components := relativePathComponents(relPath)
	if len(components) != 1 {
		return false
	}

	name := components[0]
	if strings.EqualFold(name, ".Trashes") || strings.EqualFold(name, ".Trash") || strings.EqualFold(name, "$RECYCLE.BIN") {
		return true
	}

	const prefix = ".Trash-"
	if len(name) <= len(prefix) || !strings.EqualFold(name[:len(prefix)], prefix) {
		return false
	}
	for _, char := range name[len(prefix):] {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func isSonyThumbnailDir(relPath string) bool {
	components := relativePathComponents(relPath)
	return equalFoldComponents(components, "M4ROOT", "THMBNL") ||
		equalFoldComponents(components, "PRIVATE", "M4ROOT", "THMBNL")
}

func isSonyClipXML(relPath string) bool {
	components := relativePathComponents(relPath)
	if len(components) == 3 && equalFoldComponents(components[:2], "M4ROOT", "CLIP") {
		return strings.EqualFold(filepath.Ext(components[2]), ".xml")
	}
	if len(components) == 4 && equalFoldComponents(components[:3], "PRIVATE", "M4ROOT", "CLIP") {
		return strings.EqualFold(filepath.Ext(components[3]), ".xml")
	}
	return false
}

// fileSizeTime is a composite key for the duplicate detection index
type fileSizeTime struct {
	Size      int64
	Timestamp time.Time
}

func setFinalDestinationFilename(files *[]FileInfo, currentIndex int, initialFilename string, cfg config, sizeTimeIndex map[fileSizeTime][]int) error {
	file := &(*files)[currentIndex]
	baseDir := file.DestDir
	ext := filepath.Ext(initialFilename)
	baseFilename := strings.TrimSuffix(initialFilename, ext)

	if cfg.RenameByDateTime {
		newExt := getFirstExtensionForFileType(file.FileType)
		if newExt != "" {
			ext = "." + newExt
		}
	}

	initialFilename = baseFilename + ext

	if isDuplicateInPreviousFiles(files, currentIndex, cfg.ChecksumDuplicates, sizeTimeIndex) {
		file.Status = StatusPreExisting
		file.DestName = initialFilename
		return nil
	}

	fullPath := filepath.Join(baseDir, initialFilename)
	fileExists, err := exists(fullPath)
	if err != nil {
		return fmt.Errorf("error checking file %s: %w", fullPath, err)
	}
	if !fileExists && !isNameTakenByPreviousFile(files, currentIndex, initialFilename) {
		file.DestName = initialFilename
		return nil
	}

	dup, err := isDuplicate(file, fullPath, cfg.ChecksumDuplicates)
	if err != nil {
		return err
	}
	if dup {
		file.Status = StatusPreExisting
		file.DestName = initialFilename
		return nil
	}

	for i := 1; i <= 999999; i++ {
		suffix := fmt.Sprintf("_%03d", i) // Ensure three-digit suffix
		newFilename := baseFilename + suffix + ext
		fullPath = filepath.Join(baseDir, newFilename)
		fileExists, err = exists(fullPath)
		if err != nil {
			return fmt.Errorf("error checking file %s: %w", fullPath, err)
		}
		if !fileExists && !isNameTakenByPreviousFile(files, currentIndex, newFilename) {
			file.DestName = newFilename
			return nil
		}
		dup, err = isDuplicate(file, fullPath, cfg.ChecksumDuplicates)
		if err != nil {
			return err
		}
		if dup {
			file.Status = StatusPreExisting
			file.DestName = newFilename
			return nil
		}
	}

	return fmt.Errorf("couldn't find a unique filename after 999,999 attempts")
}

func isDuplicateInPreviousFiles(files *[]FileInfo, currentIndex int, checksumDuplicates bool, sizeTimeIndex map[fileSizeTime][]int) bool {
	currentFile := &(*files)[currentIndex]
	key := fileSizeTime{Size: currentFile.Size, Timestamp: currentFile.CreationDateTime}

	indices, ok := sizeTimeIndex[key]
	if !ok {
		return false
	}

	if !checksumDuplicates {
		return true
	}

	// Calculate current file checksum if needed
	if currentFile.SourceChecksum == "" {
		checksum, err := calculateXXHash(filepath.Join(currentFile.SourceDir, currentFile.SourceName))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to calculate checksum for %s: %v\n", filepath.Join(currentFile.SourceDir, currentFile.SourceName), err)
			return false
		}
		currentFile.SourceChecksum = checksum
	}

	for _, i := range indices {
		previousFile := &(*files)[i]
		if previousFile.SourceChecksum == "" {
			checksum, err := calculateXXHash(filepath.Join(previousFile.SourceDir, previousFile.SourceName))
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to calculate checksum for %s: %v\n", filepath.Join(previousFile.SourceDir, previousFile.SourceName), err)
				continue
			}
			previousFile.SourceChecksum = checksum
		}

		if currentFile.SourceChecksum == previousFile.SourceChecksum {
			return true
		}
	}

	return false
}

func isNameTakenByPreviousFile(files *[]FileInfo, currentIndex int, proposedName string) bool {
	for i := 0; i < currentIndex; i++ {
		if (*files)[i].DestDir == (*files)[currentIndex].DestDir && (*files)[i].DestName == proposedName {
			return true
		}
	}
	return false
}

func exists(destPath string) (bool, error) {
	_, err := os.Stat(destPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func isDuplicate(file *FileInfo, destPath string, checksumDuplicates bool) (bool, error) {
	destInfo, err := os.Stat(destPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("error checking destination file %s: %w", destPath, err)
	}

	if destInfo.Size() != file.Size {
		return false, nil
	}

	if checksumDuplicates {
		srcChecksum := file.SourceChecksum
		if srcChecksum == "" {
			srcChecksum, err = calculateXXHash(filepath.Join(file.SourceDir, file.SourceName))
			if err != nil {
				return false, fmt.Errorf("failed to calculate checksum for %s: %w", filepath.Join(file.SourceDir, file.SourceName), err)
			}
			file.SourceChecksum = srcChecksum
		}

		destChecksum, err := calculateXXHash(destPath)
		if err != nil {
			return false, fmt.Errorf("failed to calculate checksum for %s: %w", destPath, err)
		}

		return srcChecksum == destChecksum, nil
	}

	return true, nil
}

func calculateXXHash(filepath string) (string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()

	hash := xxhash.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%016x", hash.Sum64()), nil
}

func setFileTimes(path string, modTime time.Time) error {
	// Set modification time only
	if err := os.Chtimes(path, modTime, modTime); err != nil {
		return fmt.Errorf("failed to set modification time: %w", err)
	}
	return nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = sourceFile.Close() }()

	sourceInfo, err := sourceFile.Stat()
	if err != nil {
		return err
	}

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}

	written, err := io.Copy(destFile, sourceFile)
	if err != nil {
		_ = destFile.Close()
		return err
	}

	if written != sourceInfo.Size() {
		_ = destFile.Close()
		return fmt.Errorf("incomplete copy: wrote %d of %d bytes", written, sourceInfo.Size())
	}

	return destFile.Close()
}

// ejectDrive ejects the specified drive using platform-appropriate tools.
func ejectDrive(sourceDir string) error {
	switch runtime.GOOS {
	case "darwin":
		return ejectDriveDarwin(sourceDir)
	case "linux":
		return ejectDriveLinux(sourceDir)
	default:
		return fmt.Errorf("auto-eject is not supported on %s", runtime.GOOS)
	}
}

// ejectDriveDarwin ejects using macOS diskutil.
func ejectDriveDarwin(sourceDir string) error {
	cmd := exec.Command("diskutil", "eject", sourceDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to eject drive %s: %v. Output: %s", sourceDir, err, string(output))
	}
	return nil
}

// ejectDriveLinux ejects using udisksctl (preferred) or umount (fallback).
func ejectDriveLinux(sourceDir string) error {
	if udisksctl, err := exec.LookPath("udisksctl"); err == nil {
		cmd := exec.Command(udisksctl, "unmount", "--no-user-interaction", "-p", sourceDir)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("udisksctl unmount failed for %s: %v. Output: %s", sourceDir, err, string(output))
		}
		return nil
	}
	cmd := exec.Command("umount", sourceDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("umount failed for %s: %v. Output: %s", sourceDir, err, string(output))
	}
	return nil
}

// availableDiskSpace returns the number of bytes available on the filesystem
// containing the given path. The path does not need to exist; the nearest
// existing ancestor directory is used.
func availableDiskSpace(path string) (uint64, error) {
	// Walk up to find an existing directory
	dir := path
	for {
		info, err := os.Stat(dir)
		if err == nil {
			if !info.IsDir() {
				dir = filepath.Dir(dir)
			}
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return 0, fmt.Errorf("no existing ancestor directory found for %s", path)
		}
		dir = parent
	}
	return availableDiskSpaceForDir(dir)
}

// checkDiskSpace verifies there is enough free space on the destination
// filesystem for the given totalBytes. Returns nil if sufficient, or an error
// describing the shortfall.
func checkDiskSpace(destDir string, totalBytes int64) error {
	if totalBytes <= 0 {
		return nil
	}
	available, err := availableDiskSpace(destDir)
	if err != nil {
		return fmt.Errorf("unable to check disk space: %w", err)
	}
	if available < uint64(totalBytes) {
		return fmt.Errorf("insufficient disk space on destination: %s available, %s needed",
			humanReadableSize(int64(available)), humanReadableSize(totalBytes))
	}
	return nil
}
