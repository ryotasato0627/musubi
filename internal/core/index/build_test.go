package index

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/parser"
	"github.com/ryotasato0627/musubi/internal/core/resolver"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

var errBoom = errors.New("boom")

// writeSkills は root/<dir>/SKILL.md を内容 files[dir] で作る。
func writeSkills(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for dir, src := range files {
		d := filepath.Join(root, filepath.FromSlash(dir))
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestF01_Build(t *testing.T) {
	root := t.TempDir()
	writeSkills(t, root, map[string]string{
		"alpha": "---\nname: alpha\ndescription: a\n---\n",
		"beta":  "---\nname: beta\ndescription: b\n---\n",
	})
	r := filepath.ToSlash(root)
	scan := scanner.Result{
		Root:      root,
		SkillFile: "SKILL.md",
		SkillDirs: []string{"alpha", "beta"},
		Misplaced: []string{"SKILL.md", "group/x/SKILL.md"},
		Errors:    []scanner.ScanError{{Path: filepath.Join(root, "locked"), Kind: scanner.ErrUnreadable, Err: errBoom}},
		Links: []scanner.Link{
			{Rel: "beta", Target: filepath.Join(string(filepath.Separator)+"shared", "beta"), OutsideRepo: true, Allowed: true},
			{Rel: "gamma", Target: filepath.Join(string(filepath.Separator)+"repo", "alpha")},
		},
		Duplicates: []scanner.Duplicate{{Rel: "gamma", Of: "alpha"}},
	}
	got := Build(scan)
	str := func(text string, line, col int) *parser.Value {
		return &parser.Value{Kind: parser.KindString, Text: text, Pos: parser.Pos{Line: line, Column: col}}
	}
	keys := []parser.Key{{Name: "name", Pos: parser.Pos{Line: 2, Column: 1}}, {Name: "description", Pos: parser.Pos{Line: 3, Column: 1}}}
	want := &Index{
		Root: r,
		Skills: []Skill{
			{ID: r + "/alpha", Name: "alpha", Dir: r + "/alpha", Root: r},
			{ID: r + "/beta", Name: "beta", Dir: r + "/beta", Root: r},
		},
		Misplaced:  []string{r + "/SKILL.md", r + "/group/x/SKILL.md"},
		ScanErrors: []ScanError{{File: r + "/locked", Kind: scanner.ErrUnreadable, Err: errBoom}},
		Links: []Link{
			{Path: r + "/beta", Target: "/shared/beta", OutsideRepo: true, Allowed: true},
			{Path: r + "/gamma", Target: "/repo/alpha"},
		},
		Duplicates:   []Duplicate{{Path: r + "/gamma", Of: r + "/alpha"}},
		Declarations: []Declaration{},
		References:   []Reference{},
		Frontmatters: []Frontmatter{
			{SkillID: r + "/alpha", File: r + "/alpha/SKILL.md", Lines: 4, Fields: parser.Frontmatter{Name: str("alpha", 2, 7), Description: str("a", 3, 14), Keys: keys}},
			{SkillID: r + "/beta", File: r + "/beta/SKILL.md", Lines: 4, Fields: parser.Frontmatter{Name: str("beta", 2, 7), Description: str("b", 3, 14), Keys: keys}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Build =\n%+v\nwant\n%+v", got, want)
	}
}

// F-06: Name は frontmatter の name。文字列で得られなければディレクトリ名のまま。
// frontmatter を読めない SKILL は Err を持ち、SKILL ファイルを読めない SKILL は ScanErrors に入る。
func TestF06_Build_Frontmatter(t *testing.T) {
	root := t.TempDir()
	writeSkills(t, root, map[string]string{
		"renamed":  "---\nname: other\ndescription: d\n---\n",
		"no-name":  "---\ndescription: d\n---\n",
		"num-name": "---\nname: 1\n---\n",
		"broken":   "# no frontmatter\n",
	})
	scan := scanner.Result{Root: root, SkillFile: "SKILL.md", SkillDirs: []string{"broken", "missing-file", "no-name", "num-name", "renamed"}}
	idx := Build(scan)
	r := filepath.ToSlash(root)

	names := map[string]string{}
	for _, s := range idx.Skills {
		names[s.ID] = s.Name
	}
	wantNames := map[string]string{
		r + "/broken": "broken", r + "/missing-file": "missing-file", r + "/no-name": "no-name",
		r + "/num-name": "num-name", r + "/renamed": "other",
	}
	if !reflect.DeepEqual(names, wantNames) {
		t.Errorf("names = %v, want %v", names, wantNames)
	}

	var ids []string
	for _, fm := range idx.Frontmatters {
		ids = append(ids, fm.SkillID)
		if (fm.SkillID == r+"/broken") != (fm.Err != nil) {
			t.Errorf("%s: Err = %v", fm.SkillID, fm.Err)
		}
	}
	wantIDs := []string{r + "/broken", r + "/no-name", r + "/num-name", r + "/renamed"}
	if !reflect.DeepEqual(ids, wantIDs) {
		t.Errorf("frontmatter skills = %q, want %q", ids, wantIDs)
	}
	if len(idx.ScanErrors) != 1 || idx.ScanErrors[0].File != r+"/missing-file/SKILL.md" || idx.ScanErrors[0].Kind != scanner.ErrUnreadable {
		t.Errorf("ScanErrors = %+v, want one unreadable error for missing-file/SKILL.md", idx.ScanErrors)
	}
}

// W001 の元：行数は最後の改行の有無と CRLF によらず同じにする。
func TestW001_CountLines(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{name: "empty", src: "", want: 0},
		{name: "one line without newline", src: "a", want: 1},
		{name: "one line with newline", src: "a\n", want: 1},
		{name: "blank line", src: "\n", want: 1},
		{name: "two lines without trailing newline", src: "a\nb", want: 2},
		{name: "crlf", src: "a\r\nb\r\n", want: 2},
		{name: "trailing blank lines", src: "a\n\n\n", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countLines([]byte(tt.src)); got != tt.want {
				t.Errorf("countLines(%q) = %d, want %d", tt.src, got, tt.want)
			}
		})
	}
}

// F-06: 依存宣言は要素ごとに Declarations に入る。空の要素と、同じキーの中の重複は除く。
// 名前は解決しない（存在しない SKILL の名前もそのまま残す）。frontmatter を読めない SKILL は含めない。
func TestF06_Build_Declarations(t *testing.T) {
	root := t.TempDir()
	writeSkills(t, root, map[string]string{
		"alpha":  "---\nname: alpha\nmetadata:\n  deps.requires: \"beta, missing,,beta\"\n  deps.related: beta\n  deps.ignore: mention\n  deps.unknown: x\n---\n",
		"beta":   "---\nname: beta\nmetadata:\n  deps.requires: alpha\n---\n",
		"broken": "---\nname: [\nmetadata:\n  deps.requires: alpha\n---\n",
	})
	res, err := scanner.Scan(root, scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	r := filepath.ToSlash(root)
	decl := func(skill string, kind DeclKind, name string, line, col int) Declaration {
		return Declaration{SkillID: r + "/" + skill, File: r + "/" + skill + "/SKILL.md", Kind: kind, Name: name, Pos: parser.Pos{Line: line, Column: col}}
	}
	want := []Declaration{
		decl("alpha", DeclRequires, "beta", 4, 19),
		decl("alpha", DeclRequires, "missing", 4, 25),
		decl("alpha", DeclRelated, "beta", 5, 17),
		decl("alpha", DeclIgnore, "mention", 6, 16),
		decl("beta", DeclRequires, "alpha", 4, 18),
	}
	if got := Build(res).Declarations; !reflect.DeepEqual(got, want) {
		t.Errorf("Declarations =\n%+v\nwant\n%+v", got, want)
	}
}

// F-04: 本文のリンクは SKILL ごとに書かれた順で References に入り、Path Resolver の結果を持つ。
// frontmatter を読めない SKILL のリンクも含める。
func TestF04_Build_References(t *testing.T) {
	root := t.TempDir()
	writeSkills(t, root, map[string]string{
		"alpha":  "---\nname: alpha\n---\n[b](../beta/SKILL.md) [m](missing.md#x) [u](https://example.com)\n",
		"beta":   "---\nname: beta\n---\n",
		"broken": "---\nname: [\n---\n[s](SKILL.md)\n",
	})
	res, err := scanner.Scan(root, scanner.Options{SkillFile: "SKILL.md"})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	r := filepath.ToSlash(root)
	ref := func(skill, dest string, col int, target resolver.Result) Reference {
		return Reference{SkillID: r + "/" + skill, File: r + "/" + skill + "/SKILL.md", Dest: dest, Pos: parser.Pos{Line: 4, Column: col}, Target: target}
	}
	want := []Reference{
		ref("alpha", "../beta/SKILL.md", 1, resolver.Result{Class: resolver.ClassOtherSkill, Path: r + "/beta/SKILL.md", Skill: "beta", Exists: true}),
		ref("alpha", "missing.md#x", 23, resolver.Result{Class: resolver.ClassSelf, Path: r + "/alpha/missing.md", Skill: "alpha"}),
		ref("alpha", "https://example.com", 41, resolver.Result{Class: resolver.ClassExternal}),
		ref("broken", "SKILL.md", 1, resolver.Result{Class: resolver.ClassSelf, Path: r + "/broken/SKILL.md", Skill: "broken", Exists: true}),
	}
	if got := Build(res).References; !reflect.DeepEqual(got, want) {
		t.Errorf("References =\n%+v\nwant\n%+v", got, want)
	}
}
