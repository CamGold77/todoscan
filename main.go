// Command todoscan walks a directory tree and reports TODO/FIXME/HACK style
// comments, grouped by tag and file.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Match represents a single matched comment line.
type Match struct {
	Tag  string
	File string
	Line int
	Text string
}

var defaultSkipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".venv":        true,
	"venv":         true,
	"dist":         true,
	"build":        true,
	"target":       true,
}

func main() {
	root := flag.String("path", ".", "directory to scan")
	tagsFlag := flag.String("tags", "TODO,FIXME,HACK,XXX", "comma-separated tags to search for")
	skipFlag := flag.String("skip", "", "comma-separated extra directory names to skip")
	failOnFound := flag.Bool("fail", false, "exit with non-zero status if any matches are found")
	flag.Parse()

	tags := parseList(*tagsFlag)
	if len(tags) == 0 {
		fmt.Fprintln(os.Stderr, "error: at least one tag is required")
		os.Exit(2)
	}

	skipDirs := make(map[string]bool, len(defaultSkipDirs))
	for k, v := range defaultSkipDirs {
		skipDirs[k] = v
	}
	for _, d := range parseList(*skipFlag) {
		skipDirs[d] = true
	}

	pattern := buildPattern(tags)

	matches, err := scan(*root, pattern, skipDirs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	printReport(os.Stdout, matches)

	if *failOnFound && len(matches) > 0 {
		os.Exit(1)
	}
}

// parseList splits a comma-separated list, trims whitespace, uppercases
// entries, and drops empty results.
func parseList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, strings.ToUpper(part))
		}
	}
	return out
}

// buildPattern compiles a case-sensitive regexp that matches any of the
// given tags followed by an optional colon and trailing text.
func buildPattern(tags []string) *regexp.Regexp {
	escaped := make([]string, len(tags))
	for i, t := range tags {
		escaped[i] = regexp.QuoteMeta(t)
	}
	expr := fmt.Sprintf(`\b(%s)\b:?\s*(.*)`, strings.Join(escaped, "|"))
	return regexp.MustCompile(expr)
}

// scan walks root, applying pattern to each text file it finds, skipping any
// directory whose base name is in skipDirs.
func scan(root string, pattern *regexp.Regexp, skipDirs map[string]bool) ([]Match, error) {
	var matches []Match

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() != "." && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		fileMatches, err := scanFile(path, pattern)
		if err != nil {
			// Skip files we can't read (permissions, etc.) instead of
			// aborting the whole scan.
			return nil
		}
		matches = append(matches, fileMatches...)
		return nil
	})

	return matches, err
}

// scanFile returns all matches found in the given file. Binary files are
// skipped.
func scanFile(path string, pattern *regexp.Regexp) ([]Match, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if isBinary(f) {
		return nil, nil
	}

	var matches []Match
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		m := pattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		matches = append(matches, Match{
			Tag:  m[1],
			File: path,
			Line: lineNum,
			Text: strings.TrimSpace(m[2]),
		})
	}

	return matches, scanner.Err()
}

// isBinary reports whether the file appears to contain binary data, based on
// the presence of a NUL byte in the first 512 bytes. It rewinds the file
// afterwards so it can be read again from the start.
func isBinary(f *os.File) bool {
	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	f.Seek(0, 0)
	return bytes.IndexByte(buf[:n], 0) != -1
}

// printReport writes matches to w, grouped by tag and then by file, each
// group sorted for stable output.
func printReport(w *os.File, matches []Match) {
	if len(matches) == 0 {
		fmt.Fprintln(w, "no matches found")
		return
	}

	byTag := make(map[string][]Match)
	for _, m := range matches {
		byTag[m.Tag] = append(byTag[m.Tag], m)
	}

	tags := make([]string, 0, len(byTag))
	for tag := range byTag {
		tags = append(tags, tag)
	}
	sort.Strings(tags)

	total := 0
	for _, tag := range tags {
		group := byTag[tag]
		sort.Slice(group, func(i, j int) bool {
			if group[i].File != group[j].File {
				return group[i].File < group[j].File
			}
			return group[i].Line < group[j].Line
		})

		fmt.Fprintf(w, "%s (%d)\n", tag, len(group))
		for _, m := range group {
			if m.Text != "" {
				fmt.Fprintf(w, "  %s:%d: %s\n", m.File, m.Line, m.Text)
			} else {
				fmt.Fprintf(w, "  %s:%d\n", m.File, m.Line)
			}
		}
		total += len(group)
	}

	fmt.Fprintf(w, "\n%d total\n", total)
}
