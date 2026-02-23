package walk

import (
	"path"
	"strings"
)

func SearchPath(searchPath string, predicate func(filePath string) (match bool, err error), fileName string) (executable string, err error) {
	for _, pathSegment := range strings.Split(searchPath, ":") {
		filePath := path.Join(pathSegment, fileName)

		match, err := predicate(filePath)
		if err != nil {
			return "", err
		}

		if match {
			return filePath, nil
		}
	}

	return "", nil
}
