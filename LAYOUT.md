# 配置

ファイルの置き場所、一覧、翻訳コマンド、確認用サイトの正本。訳し方は [TRANSLATION_POLICY.md](TRANSLATION_POLICY.md)。

パスは `original/` と `ja/` からの相対パスで、段は `/` で区切る。`capabilities/version-control` も `research/2018/dora-report` も同じ形である。シリーズ名という特別な階層は置かない。

## 記事

記事は、直下に `index.md` または `_index.md` があるディレクトリである。段数は問わない。ファイル名は原文のままにする。

記事にしないものは、単体の `.md`、PDF、図である。`research/2018/questions.md` は記事ではない。

`index.md` を持つディレクトリは Hugo の leaf bundle であり、子ページを置けない。子を持つ節は `_index.md` のままにする。`_index.md` を `index.md` に変えない。`guides/dora-metrics` は子ディレクトリが無くても、本家が `_index.md` なのでそのまま置く。隣の図は子ページではない。

`ja/<path>/` と `original/<path>/` は同じパス、同じファイル名である。

## 原文の取り込み

本家 [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/<path>/` を `original/<path>/` にコピーする。

```sh
git clone --depth 1 https://github.com/dora-team/dora.dev.git /tmp/dora.dev
rsync -a /tmp/dora.dev/hugo/content/guides/ original/guides/
```

コピーした直下の `_index.md` を開き、目次やバナーだけなら削除する。`capabilities` と `guides` の直下はこれである。本文があるものは残す。下の階層の `_index.md` は残す。

図は記事と同じディレクトリに置く。図の中の英語は訳さない。`ja/` は翻訳コマンドが作る。

## 一覧と翻訳

コマンドは `./tools` の `list` と `translate` である。一覧の根拠は `original/` である。

```sh
go run ./tools list
go run ./tools list -dir capabilities
go run ./tools list -dir research/2018
```

`-dir` が無いときは、`original/` 直下のディレクトリ名だけを出す。

`-dir` があるときは、その位置とそれより下の記事を、`original/` からのパスで1行ずつ出す。`ja/` に同じファイルがある行は、末尾にタブと `ja` を付ける。`-dir research/2018` は `research/2018` と `research/2018/...` に合い、`research/20180` には合わない。`..` と絶対パスは拒否する。

```text
capabilities/version-control	ja
research/2018
research/2018/dora-report
```

`list` の出力はそのまま `translate` の引数になる。フラグはパスより前に置く。パスを省略した `translate` はエラーにする。`-ping` だけはパス不要である。

```sh
go run ./tools translate -batch 2000 -fail-out tmp/fail capabilities/documentation-quality
go run ./tools translate guides
go run ./tools translate research/2018/dora-report
```

引数のパス以下にある記事をすべて訳す。記事ではないディレクトリなら、その下の記事である。自身が記事で子も記事なら、自身と子である。`research/2018` を訳すと年ページと `dora-report` の両方が対象になる。年ページだけを訳して子を残す指定は無い。

訳文は `ja/` の同じパスへ、原文と同じファイル名で書く。`headline` は訳す。`summary` と `subhead` は存在する方だけ訳す。無いキーは作らない。ほかの front matter は訳さない。規則の詳細は翻訳方針に従う。

日本語ファイルの本文の直前に、次の引用だけを置く。ファイル名は原文に合わせ、`index.md` か `_index.md` である。

```markdown
> **出典**: この記事は [DORA](https://dora.dev/<path>/) のコンテンツを基にしています。
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/<path>/index.md` です（CC-BY-4.0）。
```

## サイト

`site/` の Hugo が翻訳本文を持たない。`site/content/` に置くのはホームの `_index.md` だけである。記事と同じ相対パスを `site/content/` と `ja/` の両方に置かない。

```toml
[[module.mounts]]
  source = "content"
  target = "content"
[[module.mounts]]
  source = "../ja"
  target = "content"
  files = ["! GLOSSARY.md"]
[[module.mounts]]
  source = "../original"
  target = "content/original"
```

`ja/GLOSSARY.md` はページにしない。Hugo 0.171 では `excludeFiles` が無いので、`files` の `! ` で除外する。

日本語と原文の対応は、コンテンツパスの先頭に `original/` を足すか外すかだけである。

記事中のリンクは、先頭のディレクトリが `ja/` 直下にあるとき、深さに関係なくこのサイト内にする。原文ページでは同じパスを `/original/` の下にする。ページが無くても、先頭のディレクトリが `ja/` にあれば内部のままにする。`/capabilities/cloud-infrastructure/` の静的な転送はこのためである。先頭を持たないパスは `https://dora.dev` に続ける。

ホームは、`ja/` 直下のディレクトリ名と、その下の記事数だけを出す。並びはディレクトリ名順である。記事の一覧は各ディレクトリのページに置く。そこには `index.md` のページと、本文ファイルを持つ `_index.md` のページを入れる。ファイルの無い節は記事として出さない。並びはタイトル順である。

`_index.md` は節ページになる。一覧レイアウトは、その節に本文ファイルがあるとき記事として描画し、子ページがあるときはその後に子を並べる。`guides/dora-metrics` は記事だけになる。`research/2018` は記事のあとに子が並ぶ。

対訳の出力は通常ページと節に付ける。ホームには付けない。対訳リンクは、本文ファイルがあるページだけに出す。対訳は `##` の節を左右で対応させる。見出しの文字列が同じ節は、途中の節が無くてもその見出し同士を結ぶ。文字列が違うときは出現順で結ぶ。対訳ビューは、`> **出典**` で始まる先頭の引用だけを外す。

表示の切替は「日本語」「原文と並べる」「原文」である。リード文は `summary`、無ければ `subhead` を出す。`heroimage` は出さない。

ヘッダーは「dora.dev の非公式な日本語訳です。」とする。フッター、ホーム、README に「PLaMo 3 Translate による翻訳」と書く。

## 対象外

- 単体の `.md` を記事にすること。
- 本家からのコピーをコマンドにすること。
- `{{< dora_callout >}}`。`guides/dora-metrics` にあり、このサイトには shortcode が無い。その記事を載せるときに、shortcode を足すか本文を Markdown にする。
- `heroimage` を描画すること。
