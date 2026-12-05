---
title: "Documentation quality"
date: 2023-03-24T12:54:18Z
category: climate for learning
draft: false
slug: documentation-quality
core: true
headline: "Software development process全体を通じてteamsをempowerするために、正確でよく整理され、user-centricなinternal documentationを維持する。"
summary: |
    Documentation qualityはtechnical capabilitiesと相互作用してorganizational performanceを改善する。この相互作用は、software teamsがorganizationのoverarching goalsを達成するためにdeliverできるimpactを劇的に増幅する。Documentation qualityに寄与するpracticesには以下が含まれる：

    - Productsとservicesのcritical use casesをdocumentすること。
    - 既存のdocumentationを更新および編集するためのclear guidelinesを作成すること。
    - Ownersを定義すること。
    - Software development processの一部としてdocumentationを含めること。
    - Performance reviewsとpromotionsの際にdocumentation workを認識すること。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/documentation-quality/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/documentation-quality/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Internal documentationはsoftware developmentのfundamentalな部分です。DORAによる分析は、documentation qualityとorganizational performance（organizationがperformanceとprofitability goalsを満たす能力）の間にclearなlinkがあることを発見しました。Documentationはhighly technicalなworkであり、私たちのfindingsはこのworkがどれだけpay offするかを示しています。

## Measuring documentation quality
私たちのresearchでは、clarity、findability、reliabilityなどのdocumentation attributesをassessする8つのmetricsのsetを使用しました。これらのattributesをassessするために使用したstatementsについては、[2022のquestions](/research/2022/questions/)を確認できます。

## The impact of documentation
2021のresearchと同様に、documentation qualityが私たちがstudyしたすべてのtechnical practiceのimplementationを推進することを見ています。[2022のmodel](/research/2022/structural-equation-model/)は、これらのtechnical capabilitiesを支えるdocumentationを示しています。

しかし、よりexcitingなのは、documentation qualityがこれらのcapabilitiesと相互作用してorganizational performanceにimpactを与える方法です。

このinteractionとimpactは、2022にstudyしたすべてのtechnical capabilityに適用されます。以下のtableで、さまざまなtechnical capabilitiesがimplementedされたときのorganizational performanceへのliftを確認してください。Liftは、above-averageのdocumentation qualityを持つteamsでsignificantlyに増幅されます。

**Technical capabilitiesがimplementedされたときのorganizational performanceへのLift:**

| Technical Capability               | Teams with below-average documentation quality | Teams with above-average documentation quality |
|------------------------------------|:----------------------------------------------:|:----------------------------------------------:|
| Continuous delivery                | 63%                                            | 656%                                           |
| Continuous integration             | 34%                                            | 750%                                           |
| Loosely coupled teams              | 46%                                            | 313%                                           |
| Site Reliability Engineering (SRE) | 79%                                            | 343%                                           |
| Supply chain security              | 37%                                            | 451%                                           |
| Trunk-based development            | 36%                                            | 1525%                                          |
| Version Control                    | 27%                                            | 278%                                           |

## Creating quality documentation
Documentationはactivelyに作成および維持される必要があり、これにはworkが必要です。

私たちのresearchからのguidanceについては、documentation qualityを改善するためにimplementできるpracticesについて[2021 State of DevOps Report](/research/2021/dora-report/)を確認できます。

このresearchはindividual resourcesをinvestigateしていませんが、usefulなdocumentationを作成するのに役立つものがたくさんあります。自分のorganizationでは、documentation guidelinesとtrainingがあるかもしれません。Technical writersや他のdocumentation championsと作業することもあるかもしれません。ここGoogleでは、私たちのdocumentation resourcesには以下が含まれます：

- Software engineersのための[Technical Writing Courses](https://developers.google.com/tech-writing)

- [The Google developer documentation style guide](https://developers.google.com/style)

- [Software Engineering at Google](https://www.oreilly.com/library/view/software-engineering-at/9781492082781/)のdocumentation chapter

Plentyのquality documentationがあるenvironmentで作業できる幸運がある場合、それはあなたまたはorganizationの人々がそのcontentを作成しているからです。しかし、organizationがpoor qualityのdocumentationを持っている場合、good newsがあります。上記にlinkされたpracticesをimplementすることで、documentation qualityを改善し、それをshineさせることができます。
