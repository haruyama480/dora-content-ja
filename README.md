# dora-content-ja

[dora.dev](https://dora.dev) の非公式な日本語訳です。原文 [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/` を、同じ相対パスで置きます。いま翻訳があるのは capabilities（34記事）です。guides の原文は `original/guides/` にあります。

置き場所、サイト、コマンドの形は [LAYOUT.md](LAYOUT.md)。訳し方は [TRANSLATION_POLICY.md](TRANSLATION_POLICY.md)。

## 確認用サイト

翻訳ファイルは `site/` に置きません。マウントとリンクの規則は [LAYOUT.md](LAYOUT.md) です。`main` への push で GitHub Pages に公開します。

記事ページの上で「日本語」「原文と並べる」「原文」を切り替えます。原文はこのリポジトリの英語コピーを同じUIで表示します。対訳は対応する節を左右に揃え、片方をスクロールするともう片方も追従します。

https://haruyama480.github.io/dora-content-ja/

初回だけ、リポジトリの Settings → Pages → Build and deployment を GitHub Actions にしてください。

ローカル確認は [Hugo 0.171.0](https://github.com/gohugoio/hugo/releases/tag/v0.171.0) で次を実行します。

```sh
hugo server --source site
```

ドキュメントは Copyright 2026 Google LLC、[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) です。日本語は [PLaMo 3 Translate](https://huggingface.co/pfnet/plamo-3-translate-31b) による翻訳です。

## ディレクトリを足す

本家の `hugo/content/` を、同じ相対パスで `original/` にコピーしてから翻訳する。`ja/` の Markdown は翻訳コマンドが作る。図は訳さず、Markdown 以外のファイルを同じ相対パスで `ja/` にコピーする。

```sh
git clone --depth 1 https://github.com/dora-team/dora.dev.git /tmp/dora.dev
rsync -a /tmp/dora.dev/hugo/content/guides/ original/guides/
rsync -a --exclude '*.md' original/guides/ ja/guides/
go run ./tools translate -stats -batch 2000 -jobs 1 -throttle 0.5 -fail-out tmp/fail guides
```

コピーした直下の `_index.md` が目次やバナーだけなら削除する。下の階層の `_index.md` は残す。guides の直下は削除してある。

すでに `hugo server` が動いているときは、止めてから起動し直す。

```sh
hugo server --source site
```

マウント先にできた新しいディレクトリは、動いたままではページにならないことがある。翻訳が終わっていない記事の `/guides/<記事>/` は 404 になる。英語原文は `/original/guides/<記事>/` にある。

## 翻訳コマンド

```
go run ./tools list
go run ./tools translate -stats -batch 2000 -jobs 1 -throttle 0.5 -fail-out tmp/fail capabilities/documentation-quality
```
