package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// DefaultPath は設定ファイルの既定の場所（作業ディレクトリからの相対パス）。
const DefaultPath = ".musubi/config.toml"

// Config は .musubi/config.toml の内容（design.md 7 章）。
// 値の意味づけ（重大度の上書きなど）は使う側のパッケージが行う。
type Config struct {
	Musubi      MusubiSection      `toml:"musubi"`
	Frontmatter FrontmatterSection `toml:"frontmatter"`
	Inference   InferenceSection   `toml:"inference"`
	Symlinks    SymlinksSection    `toml:"symlinks"`
	UI          UISection          `toml:"ui"`
	Lint        LintSection        `toml:"lint"`
	New         NewSection         `toml:"new"`
}

// MusubiSection は [musubi]。
type MusubiSection struct {
	Schema int `toml:"schema"`
}

// FrontmatterSection は [frontmatter]。
type FrontmatterSection struct {
	Profile   string   `toml:"profile"`
	ExtraKeys []string `toml:"extra_keys"`
}

// InferenceSection は [inference]。
type InferenceSection struct {
	Mentions bool `toml:"mentions"`
	FileRefs bool `toml:"file_refs"`
}

// SymlinksSection は [symlinks]。
type SymlinksSection struct {
	AllowedTargets []string `toml:"allowed_targets"`
}

// UISection は [ui]。
type UISection struct {
	Editor string `toml:"editor"`
}

// LintSection は [lint]。
type LintSection struct {
	// Rules はルール ID から重大度（"error" / "warning" / "info" / "off" など）への上書き。
	Rules map[string]string `toml:"rules"`
}

// NewSection は [new]。
type NewSection struct {
	Template string `toml:"template"`
}

// Default は設定ファイルが無いときの既定値を返す。
func Default() Config {
	return Config{
		Musubi:      MusubiSection{Schema: 1},
		Frontmatter: FrontmatterSection{Profile: "claude-code", ExtraKeys: []string{}},
		Inference:   InferenceSection{Mentions: true, FileRefs: true},
		Symlinks:    SymlinksSection{AllowedTargets: []string{}},
		UI:          UISection{Editor: "vscode"},
		Lint:        LintSection{Rules: map[string]string{}},
		New:         NewSection{Template: ".musubi/templates/default"},
	}
}

// Error は設定ファイルの誤り（読み取り失敗・TOML の構文誤り・未知のキー）を表す。
// CLI は終了コード 2 にする（design.md 5.1、ADR-0003）。
type Error struct {
	Path string
	Msg  string
	Err  error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("設定ファイル %s: %s: %v", e.Path, e.Msg, e.Err)
	}
	return fmt.Sprintf("設定ファイル %s: %s", e.Path, e.Msg)
}

func (e *Error) Unwrap() error { return e.Err }

// Load は設定ファイルを読み込む。書かれていないキーは既定値のままにする。
//
// path が空なら DefaultPath を読み、ファイルが無ければ既定値を返す。
// path を指定した（--config）のにファイルが無い場合はエラーにする。
func Load(path string) (Config, error) {
	explicit := path != ""
	if !explicit {
		path = DefaultPath
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, fs.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, &Error{Path: path, Msg: "読み込めません", Err: err}
	}
	return Parse(path, data)
}

// Parse は TOML の内容を既定値の上に読み込む。path はエラー表示だけに使う。
// 未知のキーがあれば、すべてを並べてエラーにする。
func Parse(path string, data []byte) (Config, error) {
	cfg := Default()
	md, err := toml.NewDecoder(bytes.NewReader(data)).Decode(&cfg)
	if err != nil {
		return Config{}, &Error{Path: path, Msg: "TOML として解釈できません", Err: err}
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return Config{}, &Error{Path: path, Msg: "未知のキーがあります: " + strings.Join(keys, ", ")}
	}
	return cfg, nil
}
