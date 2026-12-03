package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	all := flag.Bool("a", false, "Include all files")
	ftype := flag.Bool("F", false, "Show file type suffix")
	//other potential options:
	//-l follow symlinks, default is to not
	//-P include matches to pattern
	//-I exclude matches to pattern
	flag.Parse()
	args := flag.Args()
	var excludeFilter func(os.FileInfo) bool
	if !*all {
		excludeFilter = shouldExclude
	}
	ok := true
	if len(args) > 0 {
		for i, dir := range args {
			if i > 0 {
				fmt.Println()
			}
			if err := tree(dir, excludeFilter, *ftype); err != nil {
				ok = false
			}
		}
	} else {
		if err := tree(".", excludeFilter, *ftype); err != nil {
			ok = false
		}
	}
	if !ok {
		os.Exit(1)
	}
}

func tree(dir string, exclude func(os.FileInfo) bool, ftype bool) error {
	info, err := os.Lstat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tree: %s: %v\n", dir, err)
		return err
	}
	if !info.IsDir() {
		if ftype {
			fmt.Printf("%s%s\n", dir, fileTypeSuffix(Info{Name: info.Name(), IsDir: false, Mode: info.Mode()}))
		} else {
			fmt.Println(dir)
		}
		return nil
	}
	fmt.Println(dir)
	return subtree(dir, exclude, ftype, "")
}

// shouldExclude reports whether the file should be omitted from the listing.
func shouldExclude(info os.FileInfo) bool {
	name := info.Name()
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") || strings.HasPrefix(name, "#") {
		return true
	}
	return false
}

type Info struct {
	Name  string
	IsDir bool
	Mode  os.FileMode
}

func readDir(dir string, exclude func(os.FileInfo) bool) ([]Info, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	result := make([]Info, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if exclude == nil || !exclude(info) {
			result = append(result, Info{Name: info.Name(), IsDir: info.IsDir(), Mode: info.Mode()})
		}
	}
	return result, nil
}

func subtree(dir string, exclude func(os.FileInfo) bool, ftype bool, indent string) error {
	infos, err := readDir(dir, exclude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tree: %s: %v\n", dir, err)
		return err
	}
	last := len(infos) - 1
	spacer := "├──"
	max := len(infos)
	var firstErr error
	for i := 0; i < max; i++ {
		info := infos[i]
		name := info.Name
		if i == last {
			spacer = "└──"
		}
		if ftype {
			fmt.Printf("%s%s %s%s\n", indent, spacer, name, fileTypeSuffix(info))
		} else {
			fmt.Printf("%s%s %s\n", indent, spacer, name)
		}
		if info.IsDir {
			var nextIndent string
			if i+1 < max {
				nextIndent = indent + "│   "
			} else {
				nextIndent = indent + "    "
			}
			if err := subtree(filepath.Join(dir, name), exclude, ftype, nextIndent); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}


func fileTypeSuffix(info Info) string {
	switch info.Mode & os.ModeType {
	case os.ModeDir:
		return "/"
	case os.ModeSymlink:
		return "@"
	case os.ModeSocket:
		return "="
	case os.ModeNamedPipe:
		return "|"
	}
	perms := info.Mode & os.ModePerm
	if (perms & 0111) != 0 {
		return "*"
	}
	return ""
}
