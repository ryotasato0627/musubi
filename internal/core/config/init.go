package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DefaultTOML は musubi init が生成する設定ファイルの内容（design.md 7 章）。
// 読み込むと Default() と同じ値になる。[lint.rules] は既定で上書きしないため、例をコメントで示す。
const DefaultTOML = `[musubi]
schema = 1
# 探索ルートは .claude/skills に固定（設定できない）

[frontmatter]
profile = "claude-code"           # "agentskills" | "claude-code"：許可キーの集合
extra_keys = []                   # 独自に許可したいキー

[inference]
mentions = true                   # 本文中の言及を推論するか
file_refs = true                  # 他SKILLへのファイル参照を推論するか

[symlinks]
allowed_targets = []              # リポジトリ外を指してよいリンク先（W007 を出さない）。相対パスはリポジトリのルートから。そのパスと配下を許可し、glob と ~ は展開しない（ADR-0015）

[ui]
editor = "vscode"                 # 「エディタで開く」のリンク先: vscode | cursor など

[lint.rules]
# W001 = "error"                  # 重大度の上書き
# I001 = "off"

[new]
template = ".musubi/templates/default"
`

// BackupIgnoreEntry は .gitignore に追加する、書き込み系コマンドの退避先（design.md 6・11 章）。
const BackupIgnoreEntry = ".musubi/backup/"

// GitignorePath は .gitignore の場所（作業ディレクトリからの相対パス）。
const GitignorePath = ".gitignore"

// InitResult は Init が行ったことを表す。
type InitResult struct {
	ConfigPath       string
	ConfigCreated    bool // false なら既に存在したので書いていない
	GitignoreUpdated bool // false なら既に BackupIgnoreEntry が書かれていた
}

// Init は設定ファイルを既定値で生成し、.gitignore に退避先を追加する（F-18）。
// configPath が空なら DefaultPath に生成する。既にある設定ファイルは上書きしない。
func Init(configPath string) (InitResult, error) {
	if configPath == "" {
		configPath = DefaultPath
	}
	res := InitResult{ConfigPath: configPath}

	created, err := writeIfAbsent(configPath, []byte(DefaultTOML))
	if err != nil {
		return res, err
	}
	res.ConfigCreated = created

	updated, err := ensureGitignoreEntry(GitignorePath, BackupIgnoreEntry)
	if err != nil {
		return res, err
	}
	res.GitignoreUpdated = updated
	return res, nil
}

// writeIfAbsent はファイルが無いときだけ新規作成する。既にあれば false を返す。
func writeIfAbsent(path string, data []byte) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, fmt.Errorf("%s を作成できません: %w", filepath.Dir(path), err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return false, nil
		}
		return false, fmt.Errorf("%s を作成できません: %w", path, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return false, fmt.Errorf("%s に書き込めません: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return false, fmt.Errorf("%s に書き込めません: %w", path, err)
	}
	return true, nil
}

// ensureGitignoreEntry は .gitignore に entry の行が無ければ末尾に追加する。
// ファイルが無ければ作る。既にあれば何もせず false を返す。
func ensureGitignoreEntry(path, entry string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("%s を読み込めません: %w", path, err)
	}
	if hasIgnoreLine(data, entry) {
		return false, nil
	}

	var add bytes.Buffer
	if len(data) > 0 && data[len(data)-1] != '\n' {
		add.WriteByte('\n')
	}
	add.WriteString(entry)
	add.WriteByte('\n')

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return false, fmt.Errorf("%s を開けません: %w", path, err)
	}
	if _, err := f.Write(add.Bytes()); err != nil {
		_ = f.Close()
		return false, fmt.Errorf("%s に書き込めません: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return false, fmt.Errorf("%s に書き込めません: %w", path, err)
	}
	return true, nil
}

// hasIgnoreLine は .gitignore に entry と同じ意味の行（先頭の / と末尾の / の有無は問わない）があるかを返す。
func hasIgnoreLine(data []byte, entry string) bool {
	want := normalizeIgnore(entry)
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if normalizeIgnore(sc.Text()) == want {
			return true
		}
	}
	return false
}

func normalizeIgnore(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "/")
	return strings.TrimSuffix(line, "/")
}
