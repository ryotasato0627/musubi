package scanner

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Options は走査の設定。SkillFile は呼び出し側（adapters）が決める。
type Options struct {
	// SkillFile は SKILL の本体ファイル名（例 "SKILL.md"）。名前は大文字小文字まで完全一致で比べる。
	SkillFile string
	// NoIgnore が true なら .gitignore と .git/info/exclude を無視する（--no-ignore）。
	NoIgnore bool
}

// ErrorKind は探索エラーの種類。
type ErrorKind string

// 探索エラーの種類（E008 の元になる事実）。
const (
	// ErrUnreadable は読み取りに失敗したこと（権限が無いなど）を表す。
	ErrUnreadable ErrorKind = "unreadable"
	// ErrBrokenLink はリンク先が存在しないシンボリックリンクを表す。
	ErrBrokenLink ErrorKind = "broken-link"
	// ErrNotDirectory は探索ルートがディレクトリでないことを表す。
	ErrNotDirectory ErrorKind = "not-directory"
)

// ScanError は探索中に起きたエラー 1 件。探索は続行し、診断にはしない（Rules 層が E008 に変換する）。
type ScanError struct {
	// Path は対象のパス。探索ルート配下なら探索ルートを含むパス（filepath 形式）。
	Path string
	Kind ErrorKind
	Err  error
}

// Result は走査で見つけた事実。診断にはしない（Rules 層が変換する）。
type Result struct {
	// Root は探索ルート（filepath.Clean 済み）。
	Root string
	// SkillDirs は SKILL のディレクトリ（<root>/<name>）。ルートからの相対パス（/ 区切り）の昇順。
	SkillDirs []string
	// Misplaced は標準配置外の SKILL ファイル（ルート直下、または 2 階層以上の深さ）。
	// ルートからの相対パス（/ 区切り）の昇順。
	Misplaced []string
	// Errors は探索エラー。Path の昇順。
	Errors []ScanError
}

// Scan は root の直下から SKILL を列挙する（design.md 2 章）。
//
//   - <root>/<name>/<SkillFile> を持つディレクトリを SKILL とし、その中ではさらに探さない
//   - ルート直下と 2 階層以上の深さにある SkillFile は SKILL として扱わず、Misplaced に記録する
//   - .gitignore（ネストしたものを含む）と .git/info/exclude で除外されたものは対象にしない
//   - シンボリックリンクはたどらない
//   - root が存在しなければ、SKILL 0 件として扱う（ADR-0014）
//
// 読み取りの失敗（root 自身を含む）と root がディレクトリでないことは Errors に記録し、探索は続行する。
// 絶対パスを得られないなど、探索を始められないときだけエラーを返す。
func Scan(root string, opts Options) (Result, error) {
	root = filepath.Clean(root)
	res := Result{Root: root, SkillDirs: []string{}, Misplaced: []string{}, Errors: []ScanError{}}

	info, err := os.Stat(root)
	if errors.Is(err, fs.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		res.Errors = append(res.Errors, ScanError{Path: root, Kind: ErrUnreadable, Err: err})
		return res, nil
	}
	if !info.IsDir() {
		res.Errors = append(res.Errors, ScanError{Path: root, Kind: ErrNotDirectory})
		return res, nil
	}

	w := walker{opts: opts, res: &res}
	if !opts.NoIgnore {
		ig, err := newIgnorer(root, w.report)
		if err != nil {
			return res, err
		}
		w.ig = ig
	}
	w.walk(root, "", w.ig)
	slices.Sort(res.SkillDirs)
	slices.Sort(res.Misplaced)
	slices.SortFunc(res.Errors, func(a, b ScanError) int { return strings.Compare(a.Path, b.Path) })
	return res, nil
}

type walker struct {
	opts Options
	res  *Result
	ig   *ignorer // NoIgnore のときは nil
}

// report は読み取りの失敗を記録する。
func (w *walker) report(p string, err error) {
	w.res.Errors = append(w.res.Errors, ScanError{Path: p, Kind: ErrUnreadable, Err: err})
}

// walk は dir（ルートからの相対パス rel）を走査する。ig は dir の親までの除外規則。
// 読み取りに失敗したら記録して、その部分だけ飛ばす。
func (w *walker) walk(dir, rel string, ig *ignorer) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		w.report(dir, err)
		return
	}
	if ig != nil {
		ig = ig.enter(dir, w.report)
	}
	depth := 0
	if rel != "" {
		depth = strings.Count(rel, "/") + 1
	}

	hasSkillFile := false
	for _, e := range entries {
		if e.Name() == w.opts.SkillFile && e.Type().IsRegular() && !ig.ignored(filepath.Join(dir, e.Name()), false) {
			hasSkillFile = true
			break
		}
	}
	if hasSkillFile {
		if depth == 1 {
			w.res.SkillDirs = append(w.res.SkillDirs, rel)
			return // SKILL の中ではさらに SKILL を探さない
		}
		w.res.Misplaced = append(w.res.Misplaced, path.Join(rel, w.opts.SkillFile))
	}

	for _, e := range entries {
		// シンボリックリンクは IsDir() が false になるので、ここではたどらない。
		if !e.IsDir() || e.Name() == ".git" {
			continue
		}
		sub := filepath.Join(dir, e.Name())
		if ig.ignored(sub, true) {
			continue
		}
		w.walk(sub, path.Join(rel, e.Name()), ig)
	}
}

// errNotFound はリポジトリのルート（.git を持つディレクトリ）が見つからないことを表す。
var errNotFound = errors.New("not found")

// findRepoRoot は dir から上へたどり、.git（ディレクトリまたはファイル）を持つ最初のディレクトリを返す。
func findRepoRoot(dir string) (string, error) {
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%s を確認できません: %w", filepath.Join(dir, ".git"), err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errNotFound
		}
		dir = parent
	}
}
