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
	// AllowedTargets はリポジトリ外でも指してよいリンク先（[symlinks].allowed_targets）。
	// 相対パスはリポジトリのルートからの相対とし、そのパス自身とその配下を許可する。
	AllowedTargets []string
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
	// SkillFile は SKILL の本体ファイル名（Options.SkillFile）。
	SkillFile string
	// Repo はリポジトリのルート（.git を持つ最も近い祖先。無ければ探索ルート。ADR-0016）の、探索ルートからの相対パス
	// （/ 区切り）。"." か "../.." のように `..` だけからなる。
	Repo string
	// SkillDirs は SKILL のディレクトリ（<root>/<name>）。ルートからの相対パス（/ 区切り）の昇順。
	SkillDirs []string
	// Misplaced は標準配置外の SKILL ファイル（ルート直下、または 2 階層以上の深さ）。
	// ルートからの相対パス（/ 区切り）の昇順。
	Misplaced []string
	// Errors は探索エラー。Path の昇順。
	Errors []ScanError
	// Links はルート直下にある、SKILL のディレクトリへのシンボリックリンク。Rel の昇順。
	// 二重検出で SkillDirs から除いたものも含む。
	Links []Link
	// Duplicates は、別の SKILL と同じ実体のため SkillDirs から除いたもの。Rel の昇順。
	Duplicates []Duplicate
	// ReferenceFiles は SkillDirs の各 SKILL の references/ 以下（深さは問わない）にある通常のファイル（I002 の元）。
	// ルートからの相対パス（/ 区切り）の昇順。除外されたものとシンボリックリンクは含めず、その先もたどらない。
	ReferenceFiles []string
}

// ReferencesDir は SKILL の中で参照用のファイルを置くディレクトリ（I002 が対象にする）。
const ReferencesDir = "references"

// Link はルート直下の SKILL へのシンボリックリンク 1 つ。
type Link struct {
	// Rel はリンク自身のルートからの相対パス（= ディレクトリ名）。
	Rel string
	// Target はリンク先の実体パス（絶対パス、シンボリックリンクを解決済み）。
	Target string
	// OutsideRepo はリンク先がリポジトリ（.git を持つ最も近い祖先。無ければ探索ルート）の外にあること。
	OutsideRepo bool
	// Allowed はリンク先が Options.AllowedTargets のどれかに含まれること。
	Allowed bool
}

// Duplicate は二重検出で除いた SKILL 1 つ。
type Duplicate struct {
	// Rel は除いたもののルートからの相対パス。
	Rel string
	// Of は残した SKILL のルートからの相対パス。
	Of string
}

// Scan は root の直下から SKILL を列挙する（design.md 2 章）。
//
//   - <root>/<name>/<SkillFile> を持つディレクトリを SKILL とし、その中ではさらに探さない
//   - ルート直下と 2 階層以上の深さにある SkillFile は SKILL として扱わず、Misplaced に記録する
//   - .gitignore（ネストしたものを含む）と .git/info/exclude で除外されたものは対象にしない
//   - ルート直下のディレクトリへのシンボリックリンクに限り、実体を解決して SKILL として扱う。
//     リンク先の中は SkillFile の有無だけを見て、さらに探さない。それ以外のシンボリックリンクはたどらない
//   - 同じ実体の SKILL が複数あれば 1 つだけ残す。リンクでないものを優先し、次にルートからの相対パスの昇順
//   - root が存在しなければ、SKILL 0 件として扱う（ADR-0014）
//
// 読み取りの失敗（root 自身を含む）と root がディレクトリでないことは Errors に記録し、探索は続行する。
// 絶対パスを得られないなど、探索を始められないときだけエラーを返す。
func Scan(root string, opts Options) (Result, error) {
	root = filepath.Clean(root)
	res := Result{Root: root, SkillFile: opts.SkillFile, Repo: ".", SkillDirs: []string{}, Misplaced: []string{}, Errors: []ScanError{}, Links: []Link{}, Duplicates: []Duplicate{}, ReferenceFiles: []string{}}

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
	// 読めない探索ルートでは、リポジトリのルートの確認（root/.git）も失敗するので先に確かめる。
	if _, err := os.ReadDir(root); err != nil {
		res.Errors = append(res.Errors, ScanError{Path: root, Kind: ErrUnreadable, Err: err})
		return res, nil
	}

	abs, err := filepath.Abs(root)
	if err != nil {
		return res, fmt.Errorf("探索ルート %s の絶対パスを得られません: %w", root, err)
	}
	base, err := findRepoRoot(abs)
	if errors.Is(err, errNotFound) {
		base = abs
	} else if err != nil {
		return res, err
	}
	if rel, err := filepath.Rel(abs, base); err == nil {
		res.Repo = filepath.ToSlash(rel)
	}

	w := walker{opts: opts, res: &res, absRoot: abs, repo: realPath(base), allowed: allowedTargets(base, opts.AllowedTargets)}
	if !opts.NoIgnore {
		w.ig = newIgnorer(abs, base, w.report)
	}
	w.walk(root, "", w.ig)
	slices.Sort(res.SkillDirs)
	slices.Sort(res.Misplaced)
	slices.SortFunc(res.Links, func(a, b Link) int { return strings.Compare(a.Rel, b.Rel) })
	w.dedupe()
	for _, dir := range res.SkillDirs {
		w.references(filepath.Join(root, filepath.FromSlash(dir), ReferencesDir), path.Join(dir, ReferencesDir), w.skillIg[dir])
	}
	slices.Sort(res.ReferenceFiles)
	slices.SortFunc(res.Errors, func(a, b ScanError) int { return strings.Compare(a.Path, b.Path) })
	return res, nil
}

type walker struct {
	opts    Options
	res     *Result
	ig      *ignorer // NoIgnore のときは nil
	absRoot string   // 探索ルートの絶対パス
	repo    string   // リポジトリのルートの実体パス
	allowed []string // 許可したリンク先の実体パス
	links   map[string]bool
	skillIg map[string]*ignorer // SKILL のディレクトリ → その中の除外規則（リンクの SKILL は nil）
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
			if w.skillIg == nil {
				w.skillIg = map[string]*ignorer{}
			}
			w.skillIg[rel] = ig
			return // SKILL の中ではさらに SKILL を探さない
		}
		w.res.Misplaced = append(w.res.Misplaced, path.Join(rel, w.opts.SkillFile))
	}

	for _, e := range entries {
		if depth == 0 && e.Type()&fs.ModeSymlink != 0 {
			// git はシンボリックリンクをファイルとして扱うので、除外の判定もファイルとして行う。
			if sub := filepath.Join(dir, e.Name()); !ig.ignored(sub, false) {
				w.link(sub, e.Name())
			}
			continue
		}
		// それ以外のシンボリックリンクは IsDir() が false になるので、ここではたどらない。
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

// references は SKILL の references/ ディレクトリ dir（ルートからの相対パス rel）以下の通常のファイルを記録する。
// dir が無い・ディレクトリでない・シンボリックリンクなら何もしない。読み取りに失敗したら記録して、その部分だけ飛ばす。
func (w *walker) references(dir, rel string, ig *ignorer) {
	info, err := os.Lstat(dir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			w.report(dir, err)
		}
		return
	}
	if !info.IsDir() || ig.ignored(dir, true) {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		w.report(dir, err)
		return
	}
	if ig != nil {
		ig = ig.enter(dir, w.report)
	}
	for _, e := range entries {
		sub, subRel := filepath.Join(dir, e.Name()), path.Join(rel, e.Name())
		switch {
		case e.IsDir():
			if e.Name() != ".git" && !ig.ignored(sub, true) {
				w.references(sub, subRel, ig)
			}
		case e.Type().IsRegular():
			if !ig.ignored(sub, false) {
				w.res.ReferenceFiles = append(w.res.ReferenceFiles, subRel)
			}
		}
	}
}

// link はルート直下のシンボリックリンク sub（名前 name）を解決し、リンク先が SKILL のディレクトリなら SKILL として記録する。
// リンク先の .gitignore は読まない（git はシンボリックリンクの先をたどらない）。
func (w *walker) link(sub, name string) {
	target, err := filepath.EvalSymlinks(filepath.Join(w.absRoot, name))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			w.res.Errors = append(w.res.Errors, ScanError{Path: sub, Kind: ErrBrokenLink, Err: err})
		} else {
			w.report(sub, err)
		}
		return
	}
	info, err := os.Stat(target)
	if err != nil {
		w.report(sub, err)
		return
	}
	if !info.IsDir() {
		return // ファイルへのリンクは SKILL ではない
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		w.report(sub, err)
		return
	}
	if !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == w.opts.SkillFile && e.Type().IsRegular() }) {
		return
	}
	w.res.SkillDirs = append(w.res.SkillDirs, name)
	w.res.Links = append(w.res.Links, Link{
		Rel:         name,
		Target:      target,
		OutsideRepo: !within(w.repo, target),
		Allowed:     slices.ContainsFunc(w.allowed, func(a string) bool { return within(a, target) }),
	})
	if w.links == nil {
		w.links = map[string]bool{}
	}
	w.links[name] = true
}

// dedupe は同じ実体の SKILL を 1 つにまとめる（design.md 2 章「二重検出」）。
// リンクでないものを残し、どれもリンクならルートからの相対パスが最も小さいものを残す。SkillDirs は昇順に並んでいること。
func (w *walker) dedupe() {
	groups := map[string][]string{} // 実体パス → SKILL（昇順）
	for _, rel := range w.res.SkillDirs {
		real := realPath(filepath.Join(w.absRoot, filepath.FromSlash(rel)))
		groups[real] = append(groups[real], rel)
	}
	keep := make([]string, 0, len(groups))
	for _, rels := range groups {
		i := max(slices.IndexFunc(rels, func(r string) bool { return !w.links[r] }), 0)
		keep = append(keep, rels[i])
		for j, r := range rels {
			if j != i {
				w.res.Duplicates = append(w.res.Duplicates, Duplicate{Rel: r, Of: rels[i]})
			}
		}
	}
	slices.Sort(keep)
	w.res.SkillDirs = keep
	slices.SortFunc(w.res.Duplicates, func(a, b Duplicate) int { return strings.Compare(a.Rel, b.Rel) })
}

// realPath は p のシンボリックリンクを解決した絶対パスを返す。解決できなければ p をそのまま返す。
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		if a, err := filepath.Abs(r); err == nil {
			return a
		}
	}
	return p
}

// allowedTargets は [symlinks].allowed_targets を実体パスにする。相対パスは base（リポジトリのルート）からの相対。
func allowedTargets(base string, targets []string) []string {
	out := make([]string, 0, len(targets))
	for _, t := range targets {
		if t == "" {
			continue
		}
		p := filepath.FromSlash(t)
		if !filepath.IsAbs(p) {
			p = filepath.Join(base, p)
		}
		out = append(out, realPath(filepath.Clean(p)))
	}
	return out
}

// within は p が dir 自身またはその配下にあるかを返す。
func within(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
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
