# ADR-0028: v0.1 では `[frontmatter].profile` の値によらず claude-code の許可キーで検証する

- 状態: 承認
- 日付: 2026-12-06
- 決定者: ryotasato0627（PR #15 のコメント、D3: 案 A）
- 関連: W003、design.md 7 章（`[frontmatter].profile`）、docs/plans/v0.1.md の PR-18、PR #15（https://github.com/ryotasato0627/musubi/pull/15#issuecomment-7449182865）、ADR-0026

## 背景

design.md 7 章の `[frontmatter].profile` は `"agentskills" | "claude-code"` を取るが、v0.1 の計画は既定の `claude-code` だけを扱い、プロファイルの切り替えは「やらないこと」にしている。`profile` に `claude-code` 以外が書かれたときの扱いが決まっていない。

## 検討した案

### 案 A: 今のまま、何も知らせずに claude-code の許可キーで検証する

- 概要: 切り替えを入れる PR で `agentskills` を扱う
- 良い点: 計画の「やらないこと」に従い、v0.1 の範囲が増えない
- 悪い点: `agentskills` を書いた人は、効いていないことに気づけない

### 案 B: v0.1 では `claude-code` 以外を設定エラー（終了コード 2）にする

- 概要: 対応していない値をはっきり拒む
- 良い点: 効いていないことに気づける
- 悪い点: design.md に書いてある値を拒むことになり、切り替えを入れるときに挙動が変わる

## 決定

案 A を採る。計画の「やらないこと」に従い、切り替えはそれを入れる PR で扱う。

## 影響

- v0.1 の W003 は、`profile` の値によらず claude-code の許可キー（ADR-0026）で判定する
- プロファイルの切り替えを入れる PR で、`agentskills` の許可キー（Agent Skills 仕様の 6 キー）と、未知の値の扱いを決める
- 見直す条件: v0.1 の利用者から、`agentskills` が効かないことへの指摘が出た場合
