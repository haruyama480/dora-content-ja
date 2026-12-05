---
title: "Continuous integration"
date: 2023-03-27T09:48:50+01:00
category: fast feedback
draft: false
core: true
headline: "Continuous integrationの取り組みにおけるよくある間違い、測定方法、改善方法について学ぶ。"
summary: "Codeが定期的にcheck inされ、各check-inがregressionsを発見するための一連のquick testsをトリガーし、developersがすぐに修正するdevelopment practice。CI processは、最終的にdeployおよびreleaseされるcanonical buildsとpackagesを作成する。"
slug: 'continuous-integration'
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/continuous-integration/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/continuous-integration/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Software systemsは複雑で、単一のfileに対する一見シンプルで自己完結したchangeが、全体のsystemに意図しないside effectsを及ぼすことがあります。多数のdevelopersが関連するsystemsで作業している場合、code updatesの調整は難しい問題であり、異なるdevelopersからのchangesは互換性がない可能性があります。

Continuous integration (CI)のpracticeは、これらの問題に対処するために作成されました。CIは、[principle](https://martinfowler.com/articles/originalContinuousIntegration.html)に従っています。何かが多くの時間とエネルギーを要する場合、それをより頻繁に行うことで、より痛みの少ないものにするよう強制するというものです。Rapid feedback loopsを作成し、developersがsmall batchesで作業することを保証することで、CIはteamsが高品質のsoftwareを生産し、継続的なsoftware developmentとmaintenanceのコストを削減し、teamsのproductivityを向上させることを可能にします。

## How to implement CI

OrganizationがCIを実践している場合、developersはすべてのworkを[main version of the code base](/capabilities/trunk-based-development)（[*trunk*](/capabilities/trunk-based-development)、*main*、または*mainline*として知られる）に定期的にintegrateします。[2015 State of DevOps Report](/research/2015/2015-state-of-devops-report.pdf#page=20) (PDF) は、developersが少なくとも毎日workをtrunkにmergeする場合、teamsがより良いパフォーマンスを発揮することを示しています。これらのautomated testsが失敗した場合、teamは問題をすぐに修正するために何をしているかを止めます。

CIは、softwareが常にworking stateにあること、およびdeveloper branchesがtrunkから大きくdivergしないことを保証します。CIのbenefitsは大きく、[research](/research/2015/2015-state-of-devops-report.pdf#page=16) (PDF) は、それがより高いdeployment frequency、より安定したsystems、およびより高品質のsoftwareにつながることを示しています。

Continuous integrationを成功裏に実装するための主要なelementsは以下の通りです：

- 各commitはsoftwareのbuildをトリガーすべきである。
- 各commitは、数分でfeedbackを提供する一連のautomated testsをトリガーすべきである。

これらのelementsを実装するには、以下が必要です：

- **An automated build process**。CIの最初のステップは、任意のenvironmentにdeployできるpackagesを作成するautomated scriptを持つことです。CI buildによって作成されたpackagesはauthoritativeであり、すべてのdownstream processesによって使用されるべきです。これらのbuildsはnumberedでrepeatableであるべきです。Build processを少なくとも1日に1回成功裏に実行すべきです。
- **A suite of [automated tests](/capabilities/test-automation)**。何もない場合は、システムのhigh-value functionalityをカバーするhandfulのunitおよび[acceptance tests](/research/2014/2014-state-of-devops-report.pdf#page=14) (PDF) を書くことから始めてください。Testsがreliableであることを確認してください。そうすれば、失敗したときに本物の問題があることがわかり、passしたときにsystemに深刻な問題がないことを自信を持って言えます。次に、すべての新しいfunctionalityがtestsでカバーされていることを確認してください。それらのtestsは迅速に実行され、developersにできるだけ早くfeedbackを与えるべきです。Testsは少なくとも1日に1回成功裏に実行されるべきです。最終的に、performanceおよびacceptance testsがある場合、developersはそれらから毎日feedbackを得るべきです。
- **A CI system that runs the build and automated tests on every check-in**。Systemはまた、statusをteamにvisibleにするべきです。これで楽しむことができます—例えば、buildがbrokenのときにklaxonsやtraffic lightsを使用して示すことができます。Email notificationsは使用しないでください。多くの人々はemail notificationsを無視するか、notificationsを隠すfilterを作成します。Chat systemでのnotificationsは、これを達成するためのより良くより人気のある方法です。

Continuous integrationは、Kent BeckとExtreme Programming communityによって[定義された](https://www.martinfowler.com/articles/continuousIntegration.html)もので、用語が起源となった場所ですが、より高いsoftware delivery performanceを予測する2つのさらなるpracticesも含みます：

- Developersがtrunk/mainlineから[small batches](/capabilities/working-in-small-batches)で作業する[trunk-based development](/capabilities/trunk-based-development)のpractice。
- Developersがcommit前にlocalでtestsを実行するpractice。

（注：このサンプルは主要セクションをカバーしています。完全版は順次生成中です。）

## What's next

- 他のarticlesとresourcesへのlinksについては、[Google Cloud DevOps page](https://dora.dev)を参照してください。
- Continuous integrationについてさらに学ぶには、Martin Fowlerの[Software delivery guide](https://martinfowler.com/delivery.html)を参照してください。
- 私たちのDevOps [research program](/)を探索してください。
- [DORA quick check](/quickcheck/)を受けて、industryの他の部分と比較してどこに立っているかを理解してください。
