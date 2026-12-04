package target

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gobwas/glob"
	"github.com/spf13/viper"
)

type fullQualifiedClassName string

var sourceFiles map[fullQualifiedClassName]string

var controllerFiles []string
var serviceFiles []string
var repositoryFiles []string

func init() {
	sourceFiles = make(map[fullQualifiedClassName]string)
}

func GetSourceFile(fqcn string) string {
	return sourceFiles[fullQualifiedClassName(fqcn)]
}

func GatherSourceFiles(target string, packages []string) (totalFiles int, err error) {
	var roots []string
	for _, pkg := range packages {
		if name := strings.TrimSpace(pkg); name != "" {
			roots = append(roots, name)
		}
	}
	if len(roots) == 0 {
		return 0, errors.New("--packages requires at least one package name")
	}

	clear(sourceFiles)
	controllerFiles, serviceFiles, repositoryFiles = nil, nil, nil
	err = filepath.Walk(target, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(info.Name(), ".java") {
			return nil
		}
		pkg, err := readJavaPackage(path, info)
		if err != nil {
			if viper.GetBool("inspect.skip") {
				log.Print(err)
				return nil
			}
			return err
		}
		for _, root := range roots {
			if pkg == root || strings.HasPrefix(pkg, root+".") {
				checkController(path)
				checkService(path)
				checkRepository(path)
				className := strings.TrimSuffix(info.Name(), ".java")
				sourceFiles[fullQualifiedClassName(pkg+"."+className)] = path
				totalFiles++
				break
			}
		}
		return nil
	})
	return
}

func checkController(path string) {
	pattern := viper.GetString("controller.fileNameGlobPattern")
	g := glob.MustCompile("**/" + pattern + ".java")
	path = strings.ReplaceAll(path, "\\", "/") // Windows OS 처리
	if g.Match(path) {
		controllerFiles = append(controllerFiles, path)
	}
}

func checkService(path string) {
	pattern := viper.GetString("service.fileNameGlobPattern")
	g := glob.MustCompile("**/" + pattern + ".java")
	path = strings.ReplaceAll(path, "\\", "/") // Windows OS 처리
	if g.Match(path) {
		serviceFiles = append(serviceFiles, path)
	}
}

func checkRepository(path string) {
	pattern := viper.GetString("repository.fileNameGlobPattern")
	g := glob.MustCompile("**/" + pattern + ".java")
	path = strings.ReplaceAll(path, "\\", "/") // Windows OS 처리
	if g.Match(path) {
		repositoryFiles = append(repositoryFiles, path)
	}
}

func GetControllerFiles() []string {
	return controllerFiles
}

func GetServiceFiles() []string {
	return serviceFiles
}

func GetRepositoryFiles() []string {
	return repositoryFiles
}

// readJavaPackage reads only the source header needed to identify its package.
func readJavaPackage(path string, info os.FileInfo) (string, error) {
	if info.Mode()&os.ModeSymlink != 0 {
		var err error
		info, err = os.Stat(path)
		if err != nil {
			return "", err
		}
	}
	if !info.Mode().IsRegular() {
		return "", nil
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	header := javaHeader{source: bufio.NewReader(file)}
	pkg := header.packageName()
	if header.err != nil && header.err != io.EOF {
		return "", fmt.Errorf("read %s: %w", path, header.err)
	}
	return pkg, nil
}
