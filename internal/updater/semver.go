package updater

import (
	"fmt"
	"strconv"
	"strings"
)

type semver struct {
	major int
	minor int
	patch int
	pre   string
}

// ParseSemver parses a tag like "v1.2.3" or "1.2.3-rc.1".
func ParseSemver(raw string) (semver, bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return semver{}, false
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	pre := ""
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return semver{}, false
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat := 0
	var err3 error
	if len(parts) == 3 {
		pat, err3 = strconv.Atoi(parts[2])
	}
	if err1 != nil || err2 != nil || err3 != nil || maj < 0 || min < 0 || pat < 0 {
		return semver{}, false
	}
	return semver{major: maj, minor: min, patch: pat, pre: pre}, true
}

// IsNewer reports whether latest is strictly newer than current.
// Non-semver dev builds consider any valid semver release newer.
func IsNewer(current, latest string) bool {
	lv, okL := ParseSemver(latest)
	if !okL {
		return false
	}
	cv, okC := ParseSemver(current)
	if !okC {
		return true
	}
	if lv.major != cv.major {
		return lv.major > cv.major
	}
	if lv.minor != cv.minor {
		return lv.minor > cv.minor
	}
	if lv.patch != cv.patch {
		return lv.patch > cv.patch
	}
	if cv.pre != "" && lv.pre == "" {
		return true
	}
	if cv.pre == "" && lv.pre != "" {
		return false
	}
	return lv.pre > cv.pre
}

// ExpectedAssetName returns the GitHub Release filename for a GOOS/GOARCH target.
func ExpectedAssetName(goos, goarch string) string {
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	return fmt.Sprintf("nsrelay-%s-%s%s", goos, goarch, ext)
}

// ParseChecksum locates the SHA-256 hex digest for assetName in a sha256sum file.
func ParseChecksum(content, assetName string) (string, bool) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		name = strings.TrimPrefix(name, "./")
		if name == assetName && len(fields[0]) == 64 {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}
