# 翻訳方針

[dora.dev](https://dora.dev) の日本語訳は、言語ごとの `ja/` と `original/` の下に、原文リポジトリ [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/` と同じ領域名で置く。現在の対象は `capabilities` のみ。ほかの領域を訳すときは、`ja/` と `original/` の両方に同じ名前のディレクトリを足す。記事中の `/capabilities/...` は、その言語ディレクトリからのパスと一致する。

## 配置

```text
original/capabilities/<slug>/index.md
ja/capabilities/<slug>/index.md
```

- ディレクトリ名とファイル名は原文の slug のままにする。
- `original/` は公式リポジトリの英語 Markdown。`ja/` はそれに対応する日本語訳。
- 各日本語ファイルの本文の直前に、出典を次の引用だけで書く。対訳ビューは `> **出典**` で始まる引用だけを取り除く。

  ```markdown
  > **出典**: この記事は [DORA](https://dora.dev/capabilities/<slug>/) のコンテンツを基にしています。
  > 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/<slug>/index.md` です（CC-BY-4.0）。
  ```
- 図は原文のファイルを、参照している記事と同じディレクトリに置く。図の中の英語は訳さない。
- 確認用サイトは `site/` に置く。ビルド時に `ja/capabilities` と `original/capabilities` をマウントする。原文は一覧には出さず、各記事の「原文」から同じUIで表示する。翻訳ファイルは `site/` に移さない。
- この日本語訳は capabilities 全体の翻訳であり、独立した長文の公表物に当たる。サイトのフッター、一覧、README に「PLaMo 3 Translate による翻訳」と書く。記事本文と出典の引用には書かない。

## 訳し方

- 文は、主張・数値・条件・ヘッジを保った自然な日本語にする。単語を一対一で置き換えない。
- 本文はです・ます調にする。見出しと箇条書きは、体言止めか「する」形でよい。
- 英語の名詞や動詞を助詞でつながない。`qualityは`、`drivesする`、`basedしている` は使わない。
- 訳す対象は `headline`、`summary`、見出し、本文、表のセル、画像の alt とする。`title`、`slug`、日付、`draft`、`core`、`category`、URL、パスは訳さない。
- 見出しの階層、順序、個数は原文と揃える。リスト、リンク先、画像パスも変えない。
- リスト記号（`-` `*` `+` と番号）の直後では改行しない。記号だけの行にしない。記号と同じ行に、続く語を書く。
- 英語のまま残すのは、次のものだけである。人名、製品名、ツール名、コマンド、識別子。公式の日本語名がない書籍・コース・記事のタイトル。用語集で「英語のまま」とした語。図の中の文字。
- それ以外の専門語は [ja/GLOSSARY.md](ja/GLOSSARY.md) の日本語を使う。表にない語は、記事を書く前に表へ足す。記事ごとに別の訳語を作らない。
- 原文にない説明、訳注、未訳である旨を本文に書かない。出典の引用は、各日本語ファイルの先頭に置く。
- 対訳ビューは `##` の節を左右で対応させる。見出しの文字列が同じ節は、途中の節が無くてもその見出し同士を結ぶ。文字列が違うときは、出現順で結ぶ。原文にない見出しは足さない。
- 手順の箇条書きは「する」形にする。「してください」を重ねない。箇条書きの末尾を「である」にしない。
- 訳した語に英語を添えない。添えるのは、日本語だけでは元の用語が特定できない名前の初出だけである。

## 訳例

条文だけでは、慣用句の直訳と出典の形がずれた。左は避け、右のように書く。

| 避けたい訳 | より良い訳 |
| --- | --- |
| `advocate for the budget` を「その予算を主張してください」 | その予算を社内で通るよう働きかける |
| `Make it safe to fail` を「失敗しても安全な状態にしてください」 | 失敗しても責められないようにする |
| `a good bet` を「良い賭けです」 | 見合う投資です |
| `a regular cadence` を「一定の周期で設ける」 | 定期的に設ける |
| `undertaken only grudgingly` を「しぶしぶ引き受けるだけの必要な負担」 | 仕方なく引き受ける負担 |
| 「非難のないポストモーテム（blameless post-mortem）」 | 非難のないポストモーテム |
| `出典: ... 原文パス: original/capabilities/...` | 上の `> **出典**` の引用。原文パスは `hugo/content/capabilities/<slug>/index.md` |
| `[delivery process](/capabilities/deployment-automation)` を title の `Deployment automation` に替える | 表示の語は「デリバリープロセス」と訳す。リンク先の title には取り替えない |
| `empowered` を「権限を与えられている」 | スキルと判断を発揮できる |
| `bring the best of themselves` を「自分の最良のものを持ち込む」 | いちばん良いところを仕事に出す |
| `proxy` を「代理する」 | 代わりの指標で表す |
| `our research program` を「私たちの研究プログラム」 | DORAの研究プログラム |
| `Explore our DevOps` の次行 `[research program](/)` を「当社の DevOps」「[リサーチプログラム](/)」 | DORAの[研究プログラム](/)。「リサーチプログラム」とは書かない |
| `-` または `*` だけの行の次にリンクを置く | 記号と同じ行に続ける。`- [DORA quick check](/quickcheck/) を受ける` |
| `How to implement` を「実装する方法」 | 「導入する方法」。ソフトウェアを実装する意味ではない |

比喩や口語は、英単語に対応する日本語を当てず、その文が述べている判断を書く。

## この版の範囲

capabilities は 34 記事。カタログの `_index.md` は含まない。各記事は、原文の節を落とさず訳す。まだこの形になっていない記事は、この方針に合わせて直す。

## ライセンス

原文のドキュメントとメディアは Copyright 2026 Google LLC で、[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) で提供されている。
