---
paths:
  - "**/*_test.go"
  - "testdata/**"
---

# テストのルール

- 標準の `testing` パッケージでテーブル駆動にする。テスト名やケース名に要件 ID・ルール ID を入れる（例 `TestE007_CaseMismatch`）
- フィクスチャは `testdata/` に「小さなリポジトリ」として置く（`testdata/<ケース名>/.claude/skills/...`）。1 ケース 1 ディレクトリで、何を検証するかが名前で分かるようにする
- 検証ルールは「診断が出る」「出ない」「境界値」を必ずそろえる
- JSON / SARIF / Mermaid / DOT の出力はゴールデンファイル（`testdata/**/*.golden`）で比較する。更新は `go test ./... -update` のようなフラグで行い、差分をレビューできるようにする
- テストは実際のリポジトリやホームディレクトリに書き込まない。書き込み系・シンボリックリンクのテストは `t.TempDir()` に組み立てる
- OS 差（大文字小文字、パス区切り、シンボリックリンクの作成権限）で結果が変わるテストは、期待値を OS ごとに分けず、設計どおり同じ結果になることを検証する。作成できない環境では `t.Skip` し理由を書く
- ネットワークに出ない。`scripts/` を実行しない
- 実装が仕様と食い違う場合、テストを実装に合わせて曲げない

## E2E テスト（testscript。ADR-0010）

テストは `cmd/musubi/main_test.go`（`TestMain` で `musubi` をコマンドとして登録）、シナリオは `testdata/script/*.txtar`。`go test ./cmd/musubi -run TestE2E/<ファイル名> -v` で 1 つだけ実行できる。

- シナリオは `testdata/script/<ユースケース>.txtar` に 1 ユースケース 1 ファイルで書く（`testdata/script/` はフィクスチャのケース名には使わない）。ファイル名と先頭のコメントに要件 ID を入れる（例 `f04-lint-nested.txtar` の先頭に `# F-04: ...`）
- 対象はユースケースだけ。各コマンドの代表的な使い方と、終了コード・stdout・stderr を確かめる。検証ルールごとの網羅は単体・結合テストで行い、E2E に持ち込まない
- 入力の SKILL リポジトリは txtar の中に書き、`--root` を使わず作業ディレクトリからの既定の探索で動かす
- パスを含む出力は、Windows の `\` も通る正規表現で検査する
- 終了コードは `exitcode <コード> musubi ...`（`cmd/musubi/main_test.go` のカスタムコマンド）で確かめる。`! exec` は 0 以外であることしか確かめられず、1 と 2 を区別できない（ADR-0009）
- シンボリックリンクは txtar で表せないので、カスタムコマンド `mksymlink <リンク> <リンク先>`（どちらも作業ディレクトリからの相対）で作るか、Go のテスト（`t.TempDir()`）で書く。作成できない環境では skip する（シナリオでは `[!symlink] skip`）
- 読めないディレクトリは `chmod 000` で作り、`[!unreadable] stop` で Windows と root の環境を除く（`[unreadable]` は `cmd/musubi/main_test.go` のカスタム条件）

## よく使うコマンド

- 単一テスト：`go test ./internal/rules -run 'TestE007_CaseMismatch' -v`
- ゴールデンファイルの更新：`go test ./... -update`（更新後は差分を確認してからコミットする）
- 手元での動作確認：`go run ./cmd/musubi lint --root testdata/<ケース名>/.claude/skills`（`--root` はテスト用に探索ルートを 1 つだけ上書きする）
