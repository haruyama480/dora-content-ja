---
title: "Finding balance in the era of tokenmaxxing"
date: 2026-06-02
updated: 2026-06-02
draft: false
authors:
    1: {name: "Evan Conaway", url: "https://www.linkedin.com/in/evanconaway/"}
headline: "トークンマキシング時代におけるバランスの模索"
type: "insights"
tags: ["AI", "Metrics", "Productivity", "Adoption", "Culture"]
summary: "ソフトウェア開発において、新たなトレンド「tokenmaxxing」が登場した。これは、組織が社内リーダーボードを通じてAIトークンの純粋な消費量を追跡・評価し、導入を促進するというものだ。こうしたゲーミフィケーションは、AIの活用に消極的な開発者に試行を促すきっかけになり得るが、トークン消費量を業績指標として扱うことは危険な罠である。"
---

> **出典**: この記事は [DORA](https://dora.dev/insights/finding-balance-in-the-era-of-tokenmaxxing/) のコンテンツを基にしています。
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/insights/finding-balance-in-the-era-of-tokenmaxxing/index.md` です（CC-BY-4.0）。

## はじめに

世界有数の競争力を誇るテック企業のいくつかが、現在、AIトークンの消費量が最も多い社員を追跡（し、報奨を付与！）するための社内リーダーボードを導入している。これは「トークンマックスィング（tokenmaxxing）」として知られるようになり、2026年初頭に登場したこの新たな慣行の推進派は、個々の開発者のマインドセットだけでなく、組織文化全体をもAI利用の拡大へと転換させるための不可欠な実質的な後押しであると考えている。AI利用そのものにインセンティブを与えて導入を促進するというこの新たな潮流は、根強い文化的な課題によって部分的に後押しされている。すなわち、開発者の相当数が依然としてAIの出力結果に懐疑的であり、継続的な利用に抵抗感を抱いているということだ。実際、[DORAの「AI支援型ソフトウェア開発の現状」レポート](/research/2025/dora-report/)では、開発者の約30%がAIの出力を「多少」あるいは「全く」信頼していないことが明らかになっている。

[一部のテック業界のリーダーは](https://www.wsj.com/cio-journal/why-some-companies-say-ai-tokenmaxxing-is-key-to-survival-e699a128)、トークンリーダーボードの究極の目的は、激しく競争し急速に変化する現在の市場において企業の生き残りを確実にするため、開発者に自らのメンタルモデルの転換を強いることにあると主張している。<sup><a href="#fn1" id="ref1">1</a></sup> 言い換えれば、「トークンを消費していなければ、進化していない」というメッセージである。

DORAでは10年以上にわたり、ソフトウェアチームが成功するための要因を研究してきた。自社の研究という視点からトークンマックスィング（tokenmaxxing）の傾向を見ると、見覚えのあるパターンが浮かび上がる。[コード行数](https://leaddeveic.substack.com/p/3-leaddevs-the-shift-tokenmaxxing)であれコミット頻度であれ、開発の歴史には、[生産性の測定・理解・最適化](https://techcrunch.com/2026/04/17/tokenmaxxing-is-making-developers-less-productive-than-they-think/)への近道を謳う、いわゆる「虚栄の指標（vanity metrics）」が溢れている。<sup><a href="#fn2" id="ref2">2</a>,<a href="#fn3" id="ref3">3</a></sup> しかし、ソフトウェア開発の測定は単一の指標よりも複雑であり、特に実際の成果の検証よりも活動の定量化を優先するトークン消費量のような指標ではなおさらである。[活動指標だけでは](https://queue.acm.org/detail.cfm?id=3454124)パフォーマンスを判断するための十分なコンテキストが得られず、単一の指標で生産性を捉えようとすることは、我々が過去に学んだ過ちである。<sup><a href="#fn4" id="ref4">4</a></sup>

AI移行に伴うノイズの中を進む今、超効率化や過剰な最適化にそれほど多くのエネルギー（およびトークン）を費やすのは時期尚早だと考える。我々は業界に対し、「マックスィング」というレトリックを脱し、パフォーマンスと成果の向上を実際に牽引するもの、すなわち**バランスとチーム全体の能力**に焦点を当てることを推奨する。

## （潜在的な）メリットと（極めて現実的な）デメリット

トークンマックス化の最も明確なメリットは、従業員の仕事への取り組み方に根本的な転換を促せる点にある。学習曲線を一種のゲーム化することで、トークンリーダーボードは、「AI導入に消極的な」開発者の探索意欲を刺激し、開発者が新しいツールを試そうとしない際に生じがちな文化的な慣性を克服するための、比較的リスクの低い手段となる。[導入が必ずしもインパクトを保証するわけではない](https://leaddeveic.substack.com/p/3-leaddevs-the-shift-tokenmaxxing)が、最低限の導入なしにチームがインパクトを出すことはできない。<sup><a href="#fn2" id="ref2-2">2</a></sup> 企業が迅速にマインドセットの転換を促す必要がある場合、[利用状況を追跡することは、開発者が新しいツールを積極的に（あるいは「アグレッシブに」）試行するよう動機付ける一つの方法となる](https://podcasts.apple.com/us/podcast/in-defense-of-tokenmaxxing/id1680633614?i=1000767645188)。<sup><a href="#fn5" id="ref5">5</a></sup>

単に最低限の導入を強制するだけでなく、個人ごとのトークン使用量を追跡することは、AIのパワーユーザーを特定するための非常に効果的な診断ツールにもなり得る。最も多くのトークンを消費している開発者を特定すれば、独自でレバレッジの高いワークフローや、極めて効果的なプロンプティング戦略を構築した人物が見つかるかもしれない。こうした上位利用者を「AIチャンピオン」へと育成することで、経営陣は彼らに同僚へのメンター役を担わせ、そのAIリテラシーをチーム全体に浸透させることができる。こうした観点から、トークン消費量の追跡は、同僚を思慮深い試行錯誤とチームのエンパワーメントへと導く先駆者を見つけ出すための貴重なツールとなる。

しかし、トークンマックスィングの最も差し迫った危険性は、「[生産性シアター](https://joereis.substack.com/p/why-tokenmaxxing-is-for-fools-a-rant)」の台頭である。<sup><a href="#fn6" id="ref6">6</a></sup> トークンの生のカウント数は単なる入力量の指標に過ぎないため、極めて容易に操作が可能であり、実質的に見せかけだけの虚栄の指標となっている。したがって、トークンのリーダーボードは、本来高めようとしている生産性そのものを損なう恐れがある。実際に、[開発者が無意味なプロジェクトで自律型エージェントを稼働させ](https://blog.pragmaticengineer.com/the-pulse-tokenmaxxing-as-a-weird-new-trend/)、単に消費量を調整して社内平均を上回ったり、ランキングの上位に登り詰めようとしたりしたという報告がある。<sup><a href="#fn7" id="ref7">7</a></sup> これはグッドハートの法則――「ある指標が目標になると、それはもはや優れた尺度ではなくなる」――の典型的な現れである。より具体的にこのシナリオで言えば、トークン指標がパフォーマンスの目標になると、トークンマックスィングを行う者がシステムを悪用して優位に立てるため、実際の作業量を測る信頼できる指標ではなくなってしまう。

パフォーマンスを誇示するための利用にとどまらず、金銭的および技術的なコストも伴う。我々は、大量のトークン消費は収穫逓減を招くという[Adnan Masood氏の主張](https://medium.com/@adnanmasood/tokenmaxxing-the-productivity-paradox-of-generative-ai-consumption-ddfe72cae8d5)に同意する。<sup><a href="#fn8" id="ref8">8</a></sup> 予算が最も多いチームであっても、コストが10倍に増加したところで、ソフトウェアデリバリーのスループットの向上はわずかなものに留まることが多く、ROIの低さやインフラ障害といったさらなる弊害は言うまでもない。予算への負担に加え、Masood氏は、こうした歯止めのない消費が膨大な技術的負債を生み出すとも指摘している。開発者がアウトプットの最大化を促されると、厳格なレビューを行わずに、AIが生成した低品質なコードを容認しやすくなる可能性が高い。

影響は技術的な面にとどまらず、文化面にも及ぶ。リーダーボードは裏目に出ることがあり、[雇用不安を助長する文化を生み出す](https://blog.pragmaticengineer.com/the-pulse-tokenmaxxing-as-a-weird-new-trend/)。<sup><a href="#fn7" id="ref7-2">7</a></sup> 従業員が、トークン指標の低さが人事評価に悪影響を及ぼしたり、AIに置き換えられたりすることを恐れると、深刻な社会的プレッシャーやストレス、バーンアウトを招く。また、リーダーボードでパフォーマンスを過剰に評価することは、知識の囲い込みを助長しかねない。協調するのではなく、同僚に勝ち抜くために[最も効果的なAI活用事例](https://www.wbur.org/onpoint/2026/04/28/tokenmaxxing-how-tech-workers-are-gamifying-their-way-to-unemployment)や戦略、プロンプトを秘匿しているという報告も耳にしている。<sup><a href="#fn9" id="ref9">9</a></sup> 結局のところ、トークンマックスィングは最も派手でコストのかかる活動に報いるものであり、組織に社会的な悪影響を及ぼすと同時に、健全なソフトウェアデリバリーパイプラインを実際に支える、地味ながら精度の高いエンジニアリングをかき消してしまう恐れがある。

トークンマックスィングやトークンリーダーボードには、特にAIの導入や試行錯誤を促すという点で確かに潜在的なメリットはあるが、（非常に現実的な）デメリットが（潜在的な）メリットを大きく上回ると我々は考えている。特に、AI利用指標が非効率なトークン利用を動機付けるために用いられる場合はなおさらである。これは、リソースの浪費、技術的負債の蓄積、開発者のバーンアウトといった不幸な結果を招く。

## トークンマックス化に代わるアプローチ

トークンマックス化をめぐる議論の本質は、実のところ「測定可能性」に関する議論である。業界が新たなパラダイムの価値を定量化することに苦慮すると、最も数えやすい指標に頼ってしまいがちだ。しかし、いかなる形態の「マックス化」も、本質的にバランスを軽視するものであり、現在のソフトウェア開発の局面においては根本的に誤った考え方である。操作可能な単一の入力を最大化することに執着するのではなく、AIによる成果をどう測定するかという、より包括的な視点へと議論を戻す必要がある。

幸いなことに、一部のエンジニアリング組織はすでにこのことに気づき、単純な消費指標からの転換を図り始めている。例えばSalesforceは、生のAI入力を具体的で完了した成果物へと変換するために設計されたフレームワークである[Agentic Work Units (AWUs)](https://www.axios.com/2026/04/15/tokenmaxxing-ai-roi-metrics)という概念を導入した。AWUsを測定することで、到達までに要した計算量とは完全に切り離して、実際にもたらされたインパクトを評価する一つの手法を提示している。<sup><a href="#fn10" id="ref10">10</a></sup>

他社は、安全に導入を促進するための、より健全な戦略に注力している。Shopifyは最近、より現実的なアプローチを採用し、AIの「リーダーボード」という概念を廃止して「利用状況ダッシュボード」に置き換えることで、不必要な競争を抑え、より良い成果に向けた責任あるAI活用を推進した。システムと予算を保護するため、同社は[「サーキットブレーカー」を導入した](https://blog.pragmaticengineer.com/the-pulse-tokenmaxxing-as-a-weird-new-trend/)。これにより、暴走した自律型エージェントを捕捉し、日次の支出の異常な急増を検知できるようにした。こうしたアプローチは、試行錯誤を促しつつ、見せかけだけの無駄な利用に対するガードレールを設けるものである。<sup><a href="#fn7" id="ref7-3">7</a></sup> 社内でAI利用指標を公開するという考え方を完全に捨て去ったわけではない点は、責任を持って実装し周知させる限り、何らかの形のリーダーボードやダッシュボードには依然として価値があることを示している。DORAでは、全社的な集計値は無意味であり、個人のスコアは有害であると考えている。そこで考えてみてほしい。会社全体でトークン数を測定したり個人間で比較したりするのではなく、チーム別、アプリケーション別、あるいはユースケース別にトークン利用量を測定した場合、どのような影響があるだろうか。

単にAIを導入・利用する段階から、真に成功を収める段階へと移行したいチームにとって、[DORA AIケイパビリティモデル](/ai/#explore-the-model)は、AIのメリットを大幅に増幅させる具体的な技術的・文化的プラクティスについて、データに基づいた指針を提供している。これらのケイパビリティ（例えば、[AIポリシーの明確化と周知](/capabilities/clear-and-communicated-ai-stance)、[ユーザー中心主義の優先](/capabilities/user-centric-focus)、[社内プラットフォームへの投資](/capabilities/platform-engineering)など）を実践することで、企業は、単なる導入や無駄な利用ではなく、AI支援を受ける開発者が活躍し、有意義な成果を出し始められるための適切な組織的条件を整えることができる。

結局のところ、AI活用の理想的なあり方とは、少数の孤立したトークンマキシマイザーがシンボリックなリーダーボードを独占し、周囲の同僚が取り残されているように見える状態ではない。AIの活用や試行を、個人競技ではなくチーム活動として捉え始める必要がある。測定可能なチーム全体の成果を軸にインセンティブを整合させれば、開発者が最も効果的なプロンプトやワークフローを共有するようになり、知識共有とコラボレーションが促進される。私たちは、より均等でバランスの取れたトークンの分配を目指すとともに、組織およびチームレベルでのAIポリシーや運用慣行の見直しを推進すべきである。

## 結論：DORAでバランスを見出す ―― 「maxxing」から脱却しよう

ここで改めて、DORAが取り組んでいることに立ち返ってみよう。生成AIがチームの能力を向上させているかを判断するために、悪用されやすい新しい指標を導入する必要はない。既存のアウトカム指標を確認すれば十分なのだ。

例えば、データプラットフォームのStarburst社は、[トークンの最大化を完全に無視し](https://www.trendingtopics.eu/tokenmaxxing-is-ai-token-consumption-a-productivity-metric-or-vanity-trap/)、代わりに標準的な[DORA指標](/guides/dora-metrics/)、開発者のベロシティ、およびインシデント解決時間を用いてAIの成果をシンプルに測定している。<sup><a href="#fn11" id="ref11">11</a></sup> 中核となるDORA指標に、具体的な効率性とリスクの指標（承認済み変更あたりのコストやコードの手戻り率など）を組み合わせることで、組織は[AIがソフトウェアデリバリーパイプラインに与える影響を正確かつ客観的に把握できる](https://medium.com/@adnanmasood/tokenmaxxing-the-productivity-paradox-of-generative-ai-consumption-ddfe72cae8d5)。<sup><a href="#fn8" id="ref8-2">8</a></sup>

AIによる影響や効率向上の測定を精査することに加え、エンジニアリングリーダーは、AI活用を促す最善の方法について内省することも有益だろう。**私たちは、強制的な導入を強いる文化を築こうとしているのか、それともテスト、学習、そしてイノベーションの文化を築こうとしているのか？**

> 何にインセンティブを与えるかには注意せよ。望んだ通りの結果を招くことになるかもしれないからだ。

トークン消費をゲーム化すれば、目に見える活動量は一時的に急増するかもしれないが、その代償としてテクニカルデットや開発者のバーンアウトを招くことになる。真に持続可能なパフォーマンスは、チームが協働できるよう権限を与え、包括的なアウトカムを測定し、構築のあり方においてバランスを見出すことから生まれる。今こそ、「maxxing」から脱却すべき時だ。

---

#### 参考文献（すべて2026年5月4日から6月1日の間に参照）

<sup id="fn1">1. Bousquette, Isabelle. “<a href="https://www.wsj.com/cio-journal/why-some-companies-say-ai-tokenmaxxing-is-key-to-survival-e699a128" target="_blank">なぜ一部の企業はAIの「トークンマックスィング」が生き残りの鍵だと言うのか。</a>” <b>The Wall Street Journal</b>, 2026年4月14日.<a href="#ref1" title="本文の脚注1に戻る">↩</a></sup><br />
<sup id="fn2">2. Carey, Scott. “<a href="https://leaddeveic.substack.com/p/3-leaddevs-the-shift-tokenmaxxing" target="_blank">#3 LeadDev’s The Shift: トークンマックスィングは新たな「コード行数」だ。</a>” <b>Substack</b>, 2026年5月15日.<a href="#ref2" title="本文の脚注2に戻る">↩</a></sup><br />
<sup id="fn3">3. Fernholz, Tim. “<a href="https://techcrunch.com/2026/04/17/tokenmaxxing-is-making-developers-less-productive-than-they-think/" target="_blank">「トークンマックスィング」が、開発者の生産性を実態以上に低く見せている。</a>” <b>TechCrunch</b>, 2026年4月17日.<a href="#ref3" title="本文の脚注3に戻る">↩</a></sup><br />
<sup id="fn4">4. Forsgren, Nicole, et al. “<a href="https://queue.acm.org/detail.cfm?id=3454124" target="_blank">開発者生産性のSPACE。</a>” <b>ACM Queue</b>, 2021年3月6日.<a href="#ref4" title="本文の脚注4に戻る">↩</a></sup><br />
<sup id="fn5">5. Whittemore, Nathaniel. “<a href="https://podcasts.apple.com/us/podcast/in-defense-of-tokenmaxxing/id1680633614?i=1000767645188" target="_blank">トークンマックスィングを擁護して。</a>” <b>The AI Daily Brief; Artificial Intelligence News and Analysis</b>, 2026年5月13日.<a href="#ref5" title="本文の脚注5に戻る">↩</a></sup><br />
<sup id="fn6">6. Reis, Joe. “<a href="https://joereis.substack.com/p/why-tokenmaxxing-is-for-fools-a-rant" target="_blank">なぜトークンマックスィングは愚か者のすることなのか。偽りの生産性への憤り。</a>” <b>Substack</b>, 2026年5月2日.<a href="#ref6" title="本文の脚注6に戻る">↩</a></sup><br />
<sup id="fn7">7. Orosz, Gergely. “<a href="https://blog.pragmaticengineer.com/the-pulse-tokenmaxxing-as-a-weird-new-trend/" target="_blank">The Pulse: 奇妙な新トレンドとしての「トークンマックスィング」。</a>” <b>The Pragmatic Engineer</b>, 2026年4月23日.<a href="#ref7" title="本文の脚注7に戻る">↩</a></sup><br />
<sup id="fn8">8. Masood, Adnan. “<a href="https://medium.com/@adnanmasood/tokenmaxxing-the-productivity-paradox-of-generative-ai-consumption-ddfe72cae8d5" target="_blank">トークンマックスィング：生成AI消費における生産性のパラドックス。</a>” <b>Medium</b>, 2026年4月20日.<a href="#ref8" title="本文の脚注8に戻る">↩</a></sup><br />
<sup id="fn9">9. Chakrabarti, Meghna. “<a href="https://www.wbur.org/onpoint/2026/04/28/tokenmaxxing-how-tech-workers-are-gamifying-their-way-to-unemployment" target="_blank">なぜテック業界は「トークンマックスィング」をしているのか。</a>” <b>On Point podcast</b>, 2026年4月28日.<a href="#ref9" title="本文の脚注9に戻る">↩</a></sup><br />
<sup id="fn10">10. Mills, Madison. “<a href="https://www.axios.com/2026/04/15/tokenmaxxing-ai-roi-metrics" target="_blank">独占：Salesforceが「トークンマックスィング」に挑む。</a>” <b>Axios</b>, 2026年4月15日.<a href="#ref10" title="本文の脚注10に戻る">↩</a></sup><br />
<sup id="fn11">11. Steinschaden, Jakob. “<a href="https://www.trendingtopics.eu/tokenmaxxing-is-ai-token-consumption-a-productivity-metric-or-vanity-trap/" target="_blank">トークンマックスィング：AIトークン消費は生産性の指標か、それとも虚栄の罠か？</a>” <b>Trending Topic EU</b>, 2026年4月23日.<a href="#ref11" title="本文の脚注11に戻る">↩</a></sup><br />
