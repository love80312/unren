package detector

import (
	"os"
	"strconv"
)

// ExplicitRenPyVersion returns the Ren'Py major version only when it is read
// from generated renpy/vc_version.py metadata. It intentionally does not use
// Python-runtime directory heuristics, since those can confuse older Ren'Py 6
// games with Ren'Py 7 or misidentify Python 3 builds. A return value of 0 means
// the metadata is missing, unsupported, or contradictory.
func ExplicitRenPyVersion(info *GameInfo) int {
	if info == nil {
		return 0
	}

	foundMajor := 0
	for _, path := range versionFileCandidates(info) {
		major := explicitRenPyMajorFromVersionFile(path)
		if major == 0 {
			continue
		}
		if foundMajor != 0 && foundMajor != major {
			return 0
		}
		foundMajor = major
	}

	if foundMajor != 7 && foundMajor != 8 {
		return 0
	}

	return foundMajor
}

// explicitRenPyMajorFromVersionFile reads a version major without filtering
// unsupported versions. This is important: a Ren'Py 6 metadata file must not
// be ignored when another candidate says Ren'Py 7 or 8, since that would hide
// contradictory installation metadata.
func explicitRenPyMajorFromVersionFile(path string) int {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 || len(data) > 1024*1024 {
		return 0
	}

	if match := renPyVersionStringPattern.FindSubmatch(data); len(match) == 2 {
		return parseAnyRenPyMajor(match[1])
	}
	if match := renPyVersionTuplePattern.FindSubmatch(data); len(match) == 2 {
		return parseAnyRenPyMajor(match[1])
	}

	return 0
}

func parseAnyRenPyMajor(value []byte) int {
	major, err := strconv.Atoi(string(value))
	if err != nil || major < 1 || major > 99 {
		return 0
	}
	return major
}
