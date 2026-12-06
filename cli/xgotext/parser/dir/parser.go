package dir

import (
	"io/fs"
	"log"
	"path/filepath"

	"github.com/leonelquinteros/gotext/cli/xgotext/parser"
)

// ParseDirFunc parses one directory
type ParseDirFunc func(filePath, basePath string, data *parser.DomainMap) error

var knownParser []ParseDirFunc

// AddParser to the known parser list
func AddParser(parser ParseDirFunc) {
	knownParser = append(knownParser, parser)
}

// ParseDir calls all known parser for each directory
func ParseDir(dirPath, basePath string, data *parser.DomainMap) error {
	var err error
	dirPath, err = filepath.Abs(dirPath)
	if err != nil {
		return err
	}
	basePath, err = filepath.Abs(basePath)
	if err != nil {
		return err
	}

	for _, parser := range knownParser {
		err := parser(dirPath, basePath, data)
		if err != nil {
			return err
		}
	}
	return nil
}

// ParseDirRec calls all known parser for each directory
func ParseDirRec(dirPath string, exclude []string, data *parser.DomainMap, verbose bool) error {
	var err error
	dirPath, err = filepath.Abs(dirPath)
	if err != nil {
		return err
	}

	excludeDirs := make(map[string]struct{}, len(exclude))
	for _, excludeDir := range exclude {
		if !filepath.IsAbs(excludeDir) {
			excludeDir = filepath.Join(dirPath, excludeDir)
		}
		excludeDir = filepath.Clean(excludeDir)

		if excludeDir != dirPath {
			excludeDirs[excludeDir] = struct{}{}
		}
	}

	return filepath.WalkDir(dirPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && entry.Type()&fs.ModeSymlink == 0 {
			if _, skip := excludeDirs[path]; skip {
				return filepath.SkipDir
			}

			if verbose {
				log.Print(path)
			}

			if err := ParseDir(path, dirPath, data); err != nil {
				return err
			}
		}
		return nil
	})
}
