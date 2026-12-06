# ADR-0027: `[frontmatter].extra_keys` は v0.1 で W003 に反映する

- 状態: 承認
- 日付: 2026-12-06
- 決定者: ryotasato0627（PR #15 のコメント、D2: 案 A）
- 関連: W003、design.md 7 章（`[frontmatter].extra_keys`）、docs/plans/v0.1.md の PR-18、PR #15（https://github.com/ryotasato0627/musubi/pull/15#issuecomment-7449182865）、ADR-0026

## 背景

design.md 7 章の設定には `[frontmatter].extra_keys`（独自に許可したいキー）がある。PR-18 は W003 を入れたが、計画の範囲に `extra_keys` が無いため反映していない。今は `extra_keys` にキーを書いても W003 は消えない。v0.1 の計画には、これを扱う PR が無い。

## 検討した案

### 案 A: v0.1 の計画に追加する

- 概要: `/release-plan update v0.1` で、既存の PR（PR-19「重大度の上書きと lint の絞り込み」など）の範囲に入れるか、新しい PR にする
- 良い点: 文書にある設定項目が効かないまま v0.1 をリリースしない
- 悪い点: v0.1 の作業が増える

### 案 B: プロファイルの切り替えと一緒に v0.2 以降に回す

- 概要: `profile` と `extra_keys` をまとめて後の版で扱う
- 良い点: v0.1 の範囲が増えない
- 悪い点: v0.1 では設定に書いても効かず、利用者が気づけない

## 決定

案 A を採る。設定項目が文書にあるのに効かない状態で v0.1 をリリースしないため。どの PR に入れるかは `/release-plan update v0.1` で決める。

## 影響

- v0.1 の計画を「要見直し」にし、`extra_keys` を扱う PR を計画に入れる（PR-18 では実装しない）
- `extra_keys` のキーは、claude-code プロファイルの許可キー（ADR-0026）に足して W003 の対象から外す
- 見直す条件: プロファイルの切り替え（ADR-0028）を v0.1 に入れることになった場合は、同じ PR にまとめる
