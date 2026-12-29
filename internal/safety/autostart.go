package safety

import (
	"path/filepath"
	"strings"
)

// IsAdminProtectedPathWithRoots reports whether exePath is an absolute path
// residing under one of the supplied administrator-protected root directories.
func IsAdminProtectedPathWithRoots(exePath string, roots []string) bool {
	if exePath == "" || len(roots) == 0 {
		return false
	}
	cleanExe := strings.ToLower(filepath.Clean(exePath))
	for _, root := range roots {
		if root == "" {
			continue
		}
		cleanRoot := strings.ToLower(filepath.Clean(root))
		if !strings.HasSuffix(cleanRoot, string(filepath.Separator)) && !strings.HasSuffix(cleanRoot, `\`) && !strings.HasSuffix(cleanRoot, `/`) {
			cleanRoot += `\`
		}
		// Handle both Windows and POSIX separators in cross-platform unit tests.
		normExe := strings.ReplaceAll(cleanExe, `/`, `\`)
		normRoot := strings.ReplaceAll(cleanRoot, `/`, `\`)
		if strings.HasPrefix(normExe, normRoot) {
			return true
		}
	}
	return false
}
