---
title: "How customization supports developer engagement"
date: 2025-09-23
updated: 2025-09-23
draft: false
authors:
    1: {name: "Edward Fraser", url: "https://www.linkedin.com/in/edward-fraser/"}
    2: {name: "Jessie Deng", url: "https://www.linkedin.com/in/jwdeng/"}
    3: {name: "Eileen Thai", url: "https://www.linkedin.com/in/eileen-thai/"}
guides:
    1: {name: "Steve Fadden", url: "https://www.linkedin.com/in/stevefadden/"}
    2: {name: "John Chuang", url: "https://www.linkedin.com/in/johncichuang/"}
type: "insights"
tags: ["AI", "Education", "Learning", "Developer Experience", "UC Berkeley"]
layout: single
summary: "AIコーディングアシスタントは機械的なタスクには長けているが、カリフォルニア大学バークレー校の学生を対象とした研究では、複雑で解釈を要する作業において摩擦や認知負荷を引き起こす可能性があることが明らかになった。AIツールを特定のタスクや好みに合わせてカスタマイズすることで、開発者はこの摩擦を軽減し、より効率的で満足度の高い開発体験を実現できる。"
---

> **出典**: この記事は [DORA](https://dora.dev/insights/customization-supports-developer-engagement/) のコンテンツを基にしています。
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/insights/customization-supports-developer-engagement/index.md` です（CC-BY-4.0）。

<p class="research-note">
本DORAインサイトは、2025年版DORAレポート <a href="/research/2025/dora-report/">『State of AI-Assisted Software Development』</a> からの抜粋である。
</p>

## 調査内容

開発業務においてAIアシスタントの普及が進む中、カリフォルニア大学バークレー校の大学院研究チームが、学生開発者がAI搭載の統合開発環境（IDE）を実際にどのように活用しているかを調査した。チームはアイトラッキングデータとインタビューを用い、経験1〜5年のPython開発者が、「馴染みのないライブラリを扱うタスク」と「難解な関数の解釈を要するタスク」という2つの短い課題にどのように取り組んだかを観察した。

本研究から得られた知見を活用することで、あらゆる経験レベルの開発者が、自身のニーズにより適した形でAIコーディングアシスタントを活用する方法を見出せる可能性がある。

## 解決策としてのカスタマイズ

摩擦を軽減し、集中した作業をより適切にサポートするために、開発者やチームはAIツールをカスタマイズできる。現在、ほとんどのIDEでは、インライン提案の切り替え、「オンデマンドのみ」モードの有効化、あるいは提案のスタイルや構造の調整といった機能が提供されている。

リポジトリレベルの設定ファイルや関連ドキュメントを活用することで、AIアシスタントに確立されたプロトコルに従わせることができる。これらの設定を試行錯誤することで、AIの挙動をさまざまなタスクの認知的要求に適合させることができ、作業の中断を減らし、AIアシスタントの有用性を高めることにつながる。

## AIが妨げになる場合

AIコーディングアシスタントは時間短縮と労力軽減を目的として設計されているが、カリフォルニア大学バークレー校の研究により、一部のタスクではかえって摩擦を生む可能性があることが分かった。例えば、学生開発者は定型コードの記述やパッケージのインストールといった機械的なタスクにはAIを活用したが、複雑なコードの解釈など深い理解が求められる場面では、AIの提案をほとんど無視した。

アイトラッキングの結果、機械的なタスクにおけるAIチャットへの視覚的注視率が約19%であったのに対し、解釈を伴うタスクでは1%未満にとどまった。この研究に参加した学生たちは、コントロール権と理解を維持するため、正確で時間を節約できる提案であっても無視し、あえて手動でタスクを完了させることが多かった。

## チームへの示唆

AIコーディングアシスタントを最大限に活用するには、開発者やチームがカスタマイズに投資すべきである。本研究は、特に開発者が馴染みのないコードを理解しようとする際、AIが認知負荷を増大させ、解釈を伴うタスクを妨げる可能性があることを示した。

重要なのは、AIによるサポートをタスクの性質や開発者の好みに合わせることである。設定を微調整することで、AIを摩擦の原因から、より効率的で満足度の高い開発体験へと変えることができる。
