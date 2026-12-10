package detector

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

var scriptVersionTuplePattern = regexp.MustCompile(`(?s)^\s*\(\s*([0-9]+)\s*,\s*[0-9]+\s*,\s*[0-9]+(?:\s*,\s*[0-9]+)?\s*\)\s*$`)

// ExplicitRenPyVersion returns the Ren'Py major version only when it can be
// established from packaged version metadata.
//
// Ren'Py's distribution process normally writes game/script_version.txt with
// repr(renpy.version_tuple[:-1]), for example "(7, 8, 2)". This file is part
// of the packaged game and is therefore the primary source for released games.
// Some SDK/runtime layouts also retain renpy/vc_version.py; that file is used
// as a secondary source and cross-checked when both are present.
//
// No Python-runtime directory heuristic is accepted here. A return value of 0
// means metadata is missing, malformed, unsupported, or contradictory.
func ExplicitRenPyVersion(info *GameInfo) int {
	if info == nil {
		return 0
	}

	foundMajor := 0

	if info.GameDir != "" {
		path := filepath.Join(info.GameDir, "script_version.txt")
		major, exists, valid := readScriptVersionFile(path)
		if exists {
			if !valid {
				return 0
			}
			if !mergeVersionMajor(&foundMajor, major) {
				return 0
			}
		}
	}

	for _, path := range versionFileCandidates(info) {
		major, exists, valid := readVCVersionFile(path)
		if !exists {
			continue
		}
		if !valid || !mergeVersionMajor(&foundMajor, major) {
			return 0
		}
	}

	if foundMajor != 7 && foundMajor != 8 {
		return 0
	}

	return foundMajor
}

func mergeVersionMajor(found *int, major int) bool {
	if major < 1 || major > 99 {
		return false
	}
	if *found != 0 && *found != major {
		return false
	}
	*found = major
	return true
}

// readScriptVersionFile reads the standard packaged game/script_version.txt.
// Ren'Py's packager writes a three-part tuple such as (7, 8, 2). If the file
// exists but is malformed, it is treated as invalid metadata rather than
// silently falling back to a weaker source.
func readScriptVersionFile(path string) (major int, exists bool, valid bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, false
		}
		return 0, true, false
	}

	if len(data) == 0 || len(data) > 1024 {
		return 0, true, false
	}

	match := scriptVersionTuplePattern.FindSubmatch(data)
	if len(match) != 2 {
		return 0, true, false
	}

	major, err = strconv.Atoi(string(match[1]))
	if err != nil || major < 1 || major > 99 {
		return 0, true, false
	}

	return major, true, true
}

// readVCVersionFile reads Ren'Py's generated renpy/vc_version.py metadata.
// It may be absent from a packaged game, so absence is not an error.
func readVCVersionFile(path string) (major int, exists bool, valid bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, false
		}
		return 0, true, false
	}
	if len(data) == 0 || len(data) > 1024*1024 {
		return 0, true, false
	}

	if match := renPyVersionStringPattern.FindSubmatch(data); len(match) == 2 {
		major, err = strconv.Atoi(string(match[1]))
		if err == nil && major >= 1 && major <= 99 {
			return major, true, true
		}
		return 0, true, false
	}

	if match := renPyVersionTuplePattern.FindSubmatch(data); len(match) == 2 {
		major, err = strconv.Atoi(string(match[1]))
		if err == nil && major >= 1 && major <= 99 {
			return major, true, true
		}
		return 0, true, false
	}

	return 0, true, false
}
