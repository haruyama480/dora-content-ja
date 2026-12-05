# 翻訳方針

[dora.dev](https://dora.dev) の日本語訳は、原文リポジトリ [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/` と同じ領域名のディレクトリに置く。現在の対象は `capabilities` のみ。ほかの領域を訳すときは、同じ階層にディレクトリを足す。

## 配置

```text
capabilities/original/<slug>/index.md
capabilities/ja/<slug>/index.md
```

- ディレクトリ名とファイル名は原文の slug のままにする。
- `original/` は公式リポジトリの英語 Markdown。`ja/` はそれに対応する日本語訳。
- 各日本語ファイルの先頭に、出典（[dora.dev](https://dora.dev) の該当ページ）、原文パス、CC-BY-4.0 を書く。
- 図は原文のファイルを、参照している記事と同じディレクトリに置く。図の中の英語は訳さない。
- 確認用サイトは `site/` に置く。ビルド時に `capabilities/ja` と `capabilities/original` をマウントする。原文は一覧には出さず、各記事の「原文」から同じUIで表示する。翻訳ファイルは `site/` に移さない。

## 訳し方

- 文の構造と意味は原文に合わせる。訳注や原文にない説明は足さない。
- 見出し階層、リスト、リンク先のパス、画像パスは変えない。リンクの表示文字は、ケイパビリティ名なら英語のタイトルのままにする。
- 専門用語は英語のまま残す。例: continuous delivery、trunk-based development、four key metrics、small batches、code freeze。
- 後から用語を日本語へ揃えるときは [capabilities/GLOSSARY.md](capabilities/GLOSSARY.md) の対応表を更新し、そこを唯一の表として一括で置換する。記事ごとに別の訳語を作らない。
- `slug`、`date`、`draft`、`core`、`category` などの識別子と、URL は訳さない。`title` も現時点では英語のままにする。本文側の `headline` と `summary` は訳す。

## この版の範囲

capabilities は 34 記事。カタログの `_index.md` は含まない。長い記事の一部は、主要セクションを中心に訳してある。

## ライセンス

原文のドキュメントとメディアは Copyright 2026 Google LLC で、[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) で提供されている。
