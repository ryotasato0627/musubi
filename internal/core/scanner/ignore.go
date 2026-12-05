package scanner

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// ignorer は .gitignore と .git/info/exclude による除外を判定する。git コマンドには依存しない（design.md 2 章）。
// 判定のパスは、リポジトリのルート（.git を持つ最も近い祖先。無ければ探索ルート）からの相対で表す。
type ignorer struct {
	base     string // リポジトリのルート（絶対パス）
	patterns []gitignore.Pattern
}

// newIgnorer は探索ルート root の親までの除外規則を読み込む。root 自身の .gitignore は enter で読む。
// 優先度の低いものから順に、.git/info/exclude、リポジトリのルートから root の親までの .gitignore を並べる。
func newIgnorer(root string) (*ignorer, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("探索ルート %s の絶対パスを得られません: %w", root, err)
	}
	base, err := findRepoRoot(abs)
	if errors.Is(err, errNotFound) {
		base = abs
	} else if err != nil {
		return nil, err
	}

	ig := &ignorer{base: base}
	if info, err := os.Stat(filepath.Join(base, ".git")); err == nil && info.IsDir() {
		ps, err := readPatterns(filepath.Join(base, ".git", "info", "exclude"), nil)
		if err != nil {
			return nil, err
		}
		ig.patterns = append(ig.patterns, ps...)
	}

	rel, err := filepath.Rel(base, abs)
	if err != nil {
		return nil, fmt.Errorf("探索ルート %s の相対パスを得られません: %w", root, err)
	}
	comps := splitPath(rel)
	for i := range comps {
		dir := filepath.Join(append([]string{base}, comps[:i]...)...)
		ps, err := readPatterns(filepath.Join(dir, ".gitignore"), comps[:i])
		if err != nil {
			return nil, err
		}
		ig.patterns = append(ig.patterns, ps...)
	}
	return ig, nil
}

// enter は dir の .gitignore を加えた除外規則を返す。ig 自身は変えない。
func (ig *ignorer) enter(dir string) (*ignorer, error) {
	comps, err := ig.components(dir)
	if err != nil {
		return nil, err
	}
	ps, err := readPatterns(filepath.Join(dir, ".gitignore"), comps)
	if err != nil {
		return nil, err
	}
	if len(ps) == 0 {
		return ig, nil
	}
	return &ignorer{base: ig.base, patterns: append(slices.Clip(ig.patterns), ps...)}, nil
}

// ignored は p が除外対象かを返す。ig が nil（--no-ignore）なら常に false。
func (ig *ignorer) ignored(p string, isDir bool) bool {
	if ig == nil || len(ig.patterns) == 0 {
		return false
	}
	comps, err := ig.components(p)
	if err != nil {
		return false
	}
	return gitignore.NewMatcher(ig.patterns).Match(comps, isDir)
}

// components は p をリポジトリのルートからの相対パスの要素に分ける。
func (ig *ignorer) components(p string) ([]string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil, fmt.Errorf("%s の絶対パスを得られません: %w", p, err)
	}
	rel, err := filepath.Rel(ig.base, abs)
	if err != nil {
		return nil, fmt.Errorf("%s の相対パスを得られません: %w", p, err)
	}
	return splitPath(rel), nil
}

// readPatterns は除外規則のファイルを読む。ファイルが無ければ空を返す。
// domain はファイルを置いたディレクトリ（リポジトリのルートからの相対パスの要素）。
func readPatterns(file string, domain []string) ([]gitignore.Pattern, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s を読み込めません: %w", file, err)
	}
	var ps []gitignore.Pattern
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ps = append(ps, gitignore.ParsePattern(line, domain))
	}
	return ps, nil
}

func splitPath(rel string) []string {
	if rel == "." || rel == "" {
		return nil
	}
	return strings.Split(filepath.ToSlash(rel), "/")
}
