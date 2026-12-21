package compare

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// AnalyzeLOC counts files, total lines, blank lines, comment lines, and code lines
// for all files matching ext under rootDir.
func AnalyzeLOC(language, rootDir, ext string) (LOCStats, error) {
	stats := LOCStats{
		Language:  language,
		RootDir:   rootDir,
		Extension: ext,
	}

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(d.Name()) != ext {
			return nil
		}

		total, code, blank, comment, err := countFileLines(path)
		if err != nil {
			return err
		}
		stats.FileCount++
		stats.TotalLines += total
		stats.CodeLines += code
		stats.BlankLines += blank
		stats.CommentLines += comment
		return nil
	})
	return stats, err
}

func countFileLines(path string) (total, code, blank, comment int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	defer f.Close()

	inBlockComment := false
	scanner := bufio.NewScanner(f)
	// Allow long lines up to 1MB.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		total++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			blank++
			continue
		}

		if inBlockComment {
			comment++
			if strings.Contains(line, "*/") {
				inBlockComment = false
			}
			continue
		}

		if strings.HasPrefix(line, "//") {
			comment++
			continue
		}

		if strings.HasPrefix(line, "/*") {
			comment++
			if !strings.Contains(line, "*/") {
				inBlockComment = true
			}
			continue
		}

		code++
	}

	if err := scanner.Err(); err != nil {
		return 0, 0, 0, 0, err
	}
	return total, code, blank, comment, nil
}
