# ADR-0023: 空白だけの description は空とみなして E006 にする

- 状態: 承認
- 日付: 2026-12-05
- 決定者: ryotasato0627（PR #14 のレビュー、D5: 案 A）
- 関連: E006、docs/plans/v0.1.md の PR-4、PR #14（https://github.com/ryotasato0627/musubi/pull/14#issuecomment-7435486143）

## 背景

E006 は「`description` が空、または 1024 文字超」だが、空白だけの値（`description: "   "`）を空とみなすかが決まっていなかった。

## 検討した案

### 案 A: 前後の空白を除いて空なら E006

- 概要: 空白だけの値も空として扱う
- 良い点: description は Claude が SKILL を選ぶ手がかりなので、中身の無い値を検出できる
- 悪い点: 文字数の数え方（1024 文字）とは別の正規化が入る

### 案 B: 文字どおり長さ 0 のときだけ E006

- 概要: 空白も 1 文字として数える
- 良い点: 規則が単純
- 悪い点: 実質的に空の description を見逃す

## 決定

案 A を採る。1024 文字の上限は空白を除かずに数える。

## 影響

- 見直す条件: Claude Code 側で description の扱いが変わった場合
