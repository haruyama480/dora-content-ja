# dora-content-ja

[dora.dev](https://dora.dev) の非公式な日本語訳です。原文 [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/` のうち、領域ごとにディレクトリを分けて置きます。

現在の対象は capabilities だけです。

```text
ja/capabilities/          日本語訳（34記事）
original/capabilities/    英語原文（34記事）
ja/GLOSSARY.md          用語対応表
site/                     確認用サイト（Hugo。翻訳本文は置かない）
```

ルールは [TRANSLATION_POLICY.md](TRANSLATION_POLICY.md) を参照してください。

## 確認用サイト

`site/` の Hugo が `ja/capabilities` と `original/capabilities` をマウントして静的ファイルを出します。翻訳ファイルは `site/` に置きません。`main` への push で GitHub Pages に公開します。

記事ページの上で「日本語」「原文と並べる」「原文」を切り替えます。原文はこのリポジトリの英語コピーを同じUIで表示します。対訳は対応する節を左右に揃え、片方をスクロールするともう片方も追従します。

https://haruyama480.github.io/dora-content-ja/

初回だけ、リポジトリの Settings → Pages → Build and deployment を GitHub Actions にしてください。

ローカル確認は [Hugo 0.171.0](https://github.com/gohugoio/hugo/releases/tag/v0.171.0) で次を実行します。

```sh
hugo server --source site
```

記事中の `/capabilities/...` は、日本語ではこのサイトの記事へ、原文では `/original/capabilities/...` へリンクします。`/research/`、`/guides/`、`/quickcheck/` などは dora.dev へリンクします。

ドキュメントは Copyright 2026 Google LLC、[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) です。日本語は [PLaMo 3 Translate](https://huggingface.co/pfnet/plamo-3-translate-31b) による翻訳です。

## 翻訳コマンド
```
go run ./translate -stats -batch 2000 -jobs 1 -throttle 0.5 -fail-out tmp/fail -slug documentation-quality
```
