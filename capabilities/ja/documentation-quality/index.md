---
title: "Documentation quality"
date: 2023-03-24T12:54:18Z
category: climate for learning
draft: false
slug: documentation-quality
core: true
headline: "ソフトウェア開発プロセスの全体を通じてチームを支えられるよう、正確で整理され、利用者中心の社内ドキュメントを維持する。"
summary: |
    ドキュメント品質は技術的な能力と相互作用し、組織のパフォーマンスを高めます。この相互作用は、ソフトウェアチームが組織の上位目標に対して出せる成果を大きく増幅します。ドキュメント品質を高めるプラクティスには、次のものがあります。

    - プロダクトとサービスの重要なユースケースを文書化する。
    - 既存のドキュメントを更新・編集するときの明確な指針を作る。
    - オーナーを決める。
    - ドキュメント作成をソフトウェア開発プロセスに組み込む。
    - 人事評価や昇進で、ドキュメントの仕事を実績として認める。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/documentation-quality/) のコンテンツを基にしています。
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/documentation-quality/index.md` です（CC-BY-4.0）。

社内ドキュメントは、ソフトウェア開発の基本的な一部です。DORAの分析では、ドキュメント品質と組織のパフォーマンス（組織が業績と収益の目標を達成する力）との間に、明確な関係があることが分かっています。ドキュメント作成は高度に技術的な仕事であり、調査結果は、この仕事がどれほど大きな成果につながるかを示しています。

## ドキュメント品質の測り方

調査では、分かりやすさ、見つけやすさ、信頼性のように、ドキュメントの特性を評価する8つの指標を使いました。これらの特性を評価するのに使った文面は、[2022年の設問](/research/2022/questions/)で確認できます。

## ドキュメントが与える影響

2021年の調査と同様に、ドキュメント品質は、調査した技術的プラクティスの実装をどれも後押ししていることが分かります。[2022年のモデル](/research/2022/structural-equation-model/)は、ドキュメントがこれらの技術的な能力を下支えしていることを示しています。

しかし、それ以上に興味深いのは、ドキュメント品質がこれらの能力と相互作用して、組織のパフォーマンスにどう影響するかです。

この相互作用と影響は、2022年に調査した技術的な能力のすべてに当てはまります。下の表は、それぞれの技術的な能力を実装したときに、組織のパフォーマンスがどれだけ伸びるかを示しています。ドキュメント品質が平均を上回るチームでは、この伸びが大幅に増えます。

**技術的な能力を実装したときの、組織のパフォーマンスの伸び:**

| 技術的な能力 | ドキュメント品質が平均を下回るチーム | ドキュメント品質が平均を上回るチーム |
|------------------------------------|:----------------------------------------------:|:----------------------------------------------:|
| 継続的デリバリー（Continuous delivery） | 63% | 656% |
| 継続的インテグレーション（Continuous integration） | 34% | 750% |
| 疎結合なチーム（Loosely coupled teams） | 46% | 313% |
| サイト信頼性エンジニアリング（SRE） | 79% | 343% |
| サプライチェーンセキュリティ（Supply chain security） | 37% | 451% |
| トランクベース開発（Trunk-based development） | 36% | 1525% |
| バージョン管理（Version Control） | 27% | 278% |

## 質の高いドキュメントを作る

ドキュメントは、意識して作り、その後も維持する必要があります。それには手間がかかります。

調査に基づく指針は、[2021 State of DevOps Report](/research/2021/dora-report/)にあります。ドキュメント品質を高めるために導入できるプラクティスを確認できます。

この調査では、特定の資料までは検討していません。役立つドキュメントを作るための資料は、ほかにも多くあります。自組織に、ドキュメントの指針や研修がある場合もあります。テクニカルライターや、ドキュメントの推進役と一緒に進められる場合もあります。Googleでは、ドキュメントに関する資料として次のものが含まれます。

- ソフトウェアエンジニア向けの [Technical Writing Courses](https://developers.google.com/tech-writing)

- [The Google developer documentation style guide](https://developers.google.com/style)

- [Software Engineering at Google](https://www.oreilly.com/library/view/software-engineering-at/9781492082781/) の、ドキュメントに関する章

質の高いドキュメントが豊富な環境で働けているなら、それは、あなたか組織の誰かがその内容を作っているからです。ドキュメントの質が低い組織にも、よい知らせがあります。上に挙げたプラクティスを導入すれば、ドキュメント品質を高め、その力を引き出せます。

_抜粋元: [Michelle Irvine](/research/team/#michelle-irvine)、[Derek DeBellis](/research/team/#derek-debellis) による [2022 State of DevOps Report data deep dive: Documentation is like sunshine](https://cloud.google.com/blog/products/devops-sre/deep-dive-into-2022-state-of-devops-report-on-documentation)。_
