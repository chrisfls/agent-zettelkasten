package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// idLayout needs the dot for fractional seconds; IDs are stored without it.
const idLayout = "20060102T150405.000Z"

var idPattern = regexp.MustCompile(`^\d{8}T\d{9}Z$`)

// archive is the notes repository.
type archive struct {
	dir    string
	gitDir string
}

func userArchive(dir string) archive {
	return archive{dir: dir, gitDir: filepath.Join(dir, ".git")}
}

// name is the archive's folder name, which `--archive` takes.
func (a archive) name() string { return filepath.Base(a.dir) }

// exists reports whether the archive's folder is a Git repository.
func (a archive) exists() bool {
	_, err := os.Stat(a.gitDir)
	return err == nil
}

// openUserArchives returns the archives that ZETTEL_HOME lists, the default
// first. On first use it clones ZETTEL_REMOTE_URL into the default archive
// when that is set, and creates an empty one otherwise. It never creates the
// others.
func openUserArchives() ([]archive, error) {
	dirs, err := archiveDirs()
	if err != nil {
		return nil, err
	}
	archives := make([]archive, len(dirs))
	seen := map[string]string{}
	for i, dir := range dirs {
		archives[i] = userArchive(dir)
		name := archives[i].name()
		if other, ok := seen[name]; ok {
			return nil, fmt.Errorf("ZETTEL_HOME lists two archives named %s, %s and %s; rename one folder", name, other, dir)
		}
		seen[name] = dir
	}
	if a := archives[0]; !a.exists() {
		remote := os.Getenv("ZETTEL_REMOTE_URL")
		if err := initArchive(a.dir, remote); err != nil {
			return nil, err
		}
		if remote != "" {
			shown, _ := redact(remote)
			fmt.Fprintln(stderr, "zettel: cloned "+shown+" into "+a.dir)
		} else {
			fmt.Fprintln(stderr, "zettel: created an archive at "+a.dir+"; add a remote with `git remote add origin <url>` to sync it")
		}
	}
	return archives, nil
}

// archiveDirs returns the folders that ZETTEL_HOME lists, split like PATH,
// else Documents/zettelkasten.
func archiveDirs() ([]string, error) {
	var dirs []string
	for _, entry := range filepath.SplitList(os.Getenv("ZETTEL_HOME")) {
		if entry == "" {
			continue
		}
		dir, err := filepath.Abs(entry)
		if err != nil {
			return nil, err
		}
		dirs = append(dirs, dir)
	}
	if len(dirs) > 0 {
		return dirs, nil
	}
	docs, err := documentsDir()
	if err != nil {
		return nil, fmt.Errorf("cannot find the Documents folder; set ZETTEL_HOME: %w", err)
	}
	return []string{filepath.Join(docs, "zettelkasten")}, nil
}

func formatID(t time.Time) string {
	return strings.Replace(t.UTC().Format(idLayout), ".", "", 1)
}

func parseID(id string) (time.Time, error) {
	if !idPattern.MatchString(id) {
		return time.Time{}, fmt.Errorf("invalid note ID %q", id)
	}
	t, err := time.Parse(idLayout, id[:15]+"."+id[15:])
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid note ID %q", id)
	}
	return t, nil
}

func (s scope) dayDir(t time.Time) string {
	return filepath.Join(s.dir, "zettels", filepath.FromSlash(t.UTC().Format("2006/2006-01/2006-01-02")))
}

func (s scope) notePath(t time.Time) string {
	return filepath.Join(s.dayDir(t), formatID(t)+".md")
}

// create writes a new note, moving to the next free millisecond on collision.
func (s scope) create(now time.Time, fm frontMatter, body string) (string, error) {
	fm.title = strings.TrimSpace(fm.title)
	fm.description = strings.TrimSpace(fm.description)
	for flag, value := range map[string]string{"--title": fm.title, "--description": fm.description} {
		if value == "" || strings.ContainsAny(value, "\r\n") {
			return "", fmt.Errorf("%s must be one non-empty line", flag)
		}
	}
	header, err := fm.render()
	if err != nil {
		return "", err
	}
	content := header + "\n" + strings.TrimSpace(body) + "\n"
	for t := now; ; t = t.Add(time.Millisecond) {
		if s.archive.idTakenElsewhere(t, s.name) {
			continue
		}
		path := s.notePath(t)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(content)
		if err = errors.Join(err, f.Close()); err != nil {
			os.Remove(path)
			return "", err
		}
		return path, nil
	}
}

// readSummary returns a note's description, from front matter or from the
// v0.3 `summary:` header.
func readSummary(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	fm, _, _, ok := splitNote(string(data))
	if !ok {
		return "", errors.New("no front matter")
	}
	if fm.title == "" {
		return "", errors.New("no `title`")
	}
	if fm.description == "" {
		return "", errors.New("no `description`")
	}
	return fm.description, nil
}

// checkZettel lists what is wrong with one zettel's front matter.
func checkZettel(path string, keys []string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	fm, body, issues, ok := splitNote(string(data))
	if !ok {
		return []string{"no front matter"}
	}
	fm = convertOld(fm, body)
	var out []string
	missing, _ := fm.textIssues(true)
	issues = append(issues, missing...)
	issues = append(issues, zettelTagIssues(fm)...)
	issues = append(issues, fm.metadataIssues()...)
	issues = append(issues, fm.unknownKeys(keys)...)
	for _, i := range issues {
		out = append(out, i.message)
	}
	return out
}

// check returns one message per malformed note in the scope.
func (s scope) check(keys []string) ([]string, error) {
	var problems []string
	root := filepath.Join(s.dir, "zettels")
	problems = append(problems, s.checkSummaries()...)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel := s.archive.rel(path)
		t, err := parseID(strings.TrimSuffix(entry.Name(), ".md"))
		if err != nil || s.notePath(t) != path {
			problems = append(problems, rel+": name or folder does not match a UTC timestamp")
			return nil
		}
		for _, msg := range checkZettel(path, keys) {
			problems = append(problems, rel+": "+msg)
		}
		return nil
	})
	if s.name == inbox {
		topics, _ := filepath.Glob(filepath.Join(s.dir, "topics", "*.md"))
		for _, t := range topics {
			problems = append(problems, s.archive.rel(t)+": "+inboxTopicAdvice)
		}
	}
	return problems, err
}

// count returns the number of files that are named and placed like notes.
func (s scope) count() int {
	n := 0
	filepath.WalkDir(filepath.Join(s.dir, "zettels"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			if t, err := parseID(strings.TrimSuffix(entry.Name(), ".md")); err == nil && s.notePath(t) == path {
				n++
			}
		}
		return nil
	})
	return n
}

// check reports problems in the layout and in every scope.
func (a archive) check() ([]string, int, error) {
	scopes, problems, err := a.scopes()
	if err != nil {
		return nil, 0, err
	}
	cfg, cfgProblems := a.loadConfig()
	problems = append(problems, cfgProblems...)
	_, localProblems := a.loadLocalConfig()
	problems = append(problems, localProblems...)
	notes := 0
	for _, s := range scopes {
		p, err := s.check(cfg.Keys)
		if err != nil {
			return nil, 0, err
		}
		problems = append(problems, p...)
		_, p = s.loadProject()
		problems = append(problems, p...)
		notes += s.count()
	}
	problems = append(problems, a.settingsProblems()...)
	ix, err := a.openIndex()
	if err != nil {
		return nil, 0, err
	}
	defer ix.Close()
	files, err := ix.strings("SELECT path FROM files WHERE kind != 'file' ORDER BY path")
	if err != nil {
		return nil, 0, err
	}
	for _, rel := range files {
		findings, err := ix.lint(cfg.Lint, rel)
		if err != nil {
			return nil, 0, err
		}
		for _, f := range findings {
			problems = append(problems, rel+": "+f)
		}
	}
	return problems, notes, nil
}

// crossProblems reports what a claims that another listed archive also
// claims, and a's notes whose repo resolves to another archive. An entry
// listed in both archives is reported in each.
func (a archive) crossProblems(archives []archive) ([]string, error) {
	var all []scope
	for _, other := range archives {
		if other.dir != a.dir && !other.exists() {
			continue
		}
		ss, _, err := other.scopes()
		if err != nil {
			return nil, err
		}
		all = append(all, ss...)
	}
	configs := map[string]projectConfig{}
	for _, s := range all {
		configs[s.dir], _ = s.loadProject()
	}
	var problems []string
	for _, s := range all {
		if s.archive.dir != a.dir {
			continue
		}
		for _, list := range []struct {
			key, file string
			entries   []string
		}{{"repos", sharedConfig, configs[s.dir].repos}, {"paths", localConfig, configs[s.dir].paths}} {
			for _, e := range list.entries {
				claims, err := claimsElsewhere(archives, a, list.key, e)
				if err != nil {
					return nil, err
				}
				if len(claims) > 0 {
					problems = append(problems, fmt.Sprintf("%s/%s: %s is claimed by %s too; keep it in one archive", s.name, list.file, e, joinNames(claims)))
				}
			}
		}
	}

	ix, err := a.openIndex()
	if err != nil {
		return nil, err
	}
	defer ix.Close()
	rows, err := ix.db.Query("SELECT path, repo, branch FROM files WHERE kind != 'file' AND repo != '' ORDER BY path")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var rel, remote, branch string
		if err := rows.Scan(&rel, &remote, &branch); err != nil {
			return nil, err
		}
		best := noMatch
		var claims []string
		here := false
		for _, s := range all {
			for _, e := range configs[s.dir].repos {
				kind := matchEntry(e, remote, branch)
				if kind < best {
					best, claims, here = kind, nil, false
				}
				if kind == best && kind != noMatch {
					claims = append(claims, fmt.Sprintf("%s (%s: %s)", s.archive.name(), s.name, e))
					here = here || s.archive.dir == a.dir
				}
			}
		}
		if len(claims) > 0 && !here {
			problems = append(problems, fmt.Sprintf("%s: repo %s resolves to %s; move the note there", rel, repoValue(remote, branch), joinNames(claims)))
		}
	}
	return problems, rows.Err()
}

func (a archive) rel(path string) string {
	rel, err := filepath.Rel(a.dir, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}

// idTakenElsewhere reports whether another scope has a note with t's ID, as
// IDs are unique across the archive.
func (a archive) idTakenElsewhere(t time.Time, except string) bool {
	entries, _ := os.ReadDir(a.dir)
	for _, e := range entries {
		if e.IsDir() && e.Name() != except && e.Name()[0] != '.' {
			if _, err := os.Stat(a.scope(e.Name()).notePath(t)); err == nil {
				return true
			}
		}
	}
	return false
}
