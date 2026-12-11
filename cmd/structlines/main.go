// Command structlines reports, or with -fix rewrites, keyed struct literals that put more than
// one field on a line.
//
//	structlines [-base REV] [-fix] [path ...]
//
// With no path it checks the Go files under the current directory. With -base it checks only the
// lines that differ from REV, so a project can adopt the rule without reformatting old code.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/rizkyekoputra/structlines"
)

var (
	hunkHeader = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)
	// generated is the marker defined at https://pkg.go.dev/cmd/go#hdr-Generate_Go_files_by_processing_source.
	generated = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.$`)
)

func main() {
	base := flag.String("base", "", "git revision to compare against; only changed lines are checked")
	fix := flag.Bool("fix", false, "rewrite the files instead of reporting")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: structlines [-base REV] [-fix] [path ...]")
		flag.PrintDefaults()
	}
	flag.Parse()

	files, err := goFiles(flag.Args(), *base)
	if err != nil {
		fatal(err)
	}
	failed := false
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			fatal(err)
		}
		if generated.Match(src) {
			continue
		}
		var changed structlines.Lines
		if *base != "" {
			if changed, err = changedLines(*base, file); err != nil {
				fatal(err)
			}
		}
		if *fix {
			out, err := structlines.Fix(file, src, changed)
			if err != nil {
				fatal(fmt.Errorf("%s: %w", file, err))
			}
			if !bytes.Equal(out, src) {
				if err := os.WriteFile(file, out, 0o644); err != nil {
					fatal(err)
				}
				fmt.Println("fixed", file)
			}
			continue
		}
		lines, err := structlines.Check(file, src, changed)
		if err != nil {
			fatal(fmt.Errorf("%s: %w", file, err))
		}
		for _, line := range lines {
			failed = true
			fmt.Printf("%s:%d: put each struct field on its own line (structlines)\n", file, line)
		}
	}
	if failed {
		fmt.Println("run `structlines -fix` to rewrite them")
		os.Exit(1)
	}
}

// goFiles returns the Go files to check: the given files and directories, or with -base and no
// path the files changed since the base, or else everything under the current directory.
func goFiles(paths []string, base string) ([]string, error) {
	if len(paths) == 0 && base != "" {
		out, err := exec.Command("git", "diff", "--relative", "--name-only", "--diff-filter=AM", base, "--", "*.go").Output()
		if err != nil {
			return nil, fmt.Errorf("git diff against %s: %w", base, err)
		}
		var files []string
		sc := bufio.NewScanner(bytes.NewReader(out))
		for sc.Scan() {
			if name := strings.TrimSpace(sc.Text()); name != "" {
				files = append(files, name)
			}
		}
		return files, sc.Err()
	}
	if len(paths) == 0 {
		paths = []string{"."}
	}
	var files []string
	for _, p := range paths {
		err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && path != p && (strings.HasPrefix(d.Name(), ".") || d.Name() == "vendor" || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			if !d.IsDir() && strings.HasSuffix(path, ".go") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// changedLines returns the new-file line numbers of file that differ from base.
func changedLines(base, file string) (structlines.Lines, error) {
	out, err := exec.Command("git", "diff", "--relative", "-U0", base, "--", file).Output()
	if err != nil {
		return nil, fmt.Errorf("git diff %s: %w", file, err)
	}
	lines := map[int]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		m := hunkHeader.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		start, _ := strconv.Atoi(m[1])
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		for l := start; l < start+count; l++ {
			lines[l] = true
		}
	}
	return func(line int) bool { return lines[line] }, sc.Err()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "structlines:", err)
	os.Exit(2)
}
