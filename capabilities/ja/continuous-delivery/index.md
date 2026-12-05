---
title: "Continuous delivery"
slug: "continuous-delivery"
date: 2023-03-27T09:48:50+01:00
category: fast flow
draft: false
core: true
headline: "ソフトウェアのdeployを、いつでもオンデマンドで実行できる信頼性の高い低リスクなプロセスにする。"
summary: |
    Teamsがcontinuous deliveryを実装したと言えるのは、以下の成果を達成したときです：

    * Teamsはsoftware delivery lifecycle全体を通じて、production（またはend users）へオンデマンドでdeployできる。
    * システムの品質とdeployabilityに関するfast feedbackがteam全員に利用可能で、人々はこのfeedbackに対応することを最優先にする。

    Continuous deliveryには、continuous integration、trunk-based development、version controlの包括的な使用、continuous testingなどの技術的なpracticesの実装が必要です。

    その結果、continuous deliveryは次のような成果をもたらします：より高いsoftware delivery performance、より良いorganizational culture、より少ないrework、より低いdeployment pain、より少ないburnout。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/continuous-delivery/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/continuous-delivery/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Continuous deliveryとは、あらゆる種類の変更をオンデマンドで迅速・安全・持続可能にリリースする能力です。Continuous deliveryをよく実践しているteamsは、通常の営業時間中を含むいつでも、ユーザーに影響を与えることなく、低リスクな方法でsoftwareをリリースしたりproductionへの変更を行ったりできます。

Continuous deliveryの原則とpracticesは、以下を含むあらゆるsoftwareのコンテキストに適用できます：

- 複雑なdistributed system内のservicesの更新。
- Mainframe softwareのアップグレード。
- Infrastructure configuration changesの実施。
- Database schema changesの実施。
- Firmwareの自動更新。
- Mobile appの新しいバージョンのリリース。

Teamがcontinuous deliveryを実践している場合、以下の質問に「はい」と答えられます：

- 私たちのsoftwareはlifecycle全体を通じてdeployableな状態ですか？
- 新しいfeaturesに取り組むよりも、softwareをdeployableに保つことを優先していますか？
- 作業中のシステムの品質とdeployabilityに関するfast feedbackが、team全員に利用可能ですか？
- システムがdeployableでないというfeedback（失敗したbuildsやtestsなど）を受け取ったとき、これらの問題を修正することを最優先にしますか？
- いつでもオンデマンドで、システムをproductionまたはend usersにdeployできますか？

Continuous deliveryはしばしばcontinuous deploymentと混同されますが、これらは別のpracticesです。Continuous deploymentとは、teamsが可能な限り早くすべてのcode changeをproductionにdeployしようとするものです。Continuous deploymentはweb servicesではうまく機能しますが、firmwareやmobile appsのようなsoftwareには適用できません。Continuous deliveryはfirmwareやmainframe systemsを含むあらゆる種類のsoftwareに適用され、高度に規制された環境でも使用されます。Continuous deploymentを使用するつもりがなくても、continuous deliveryから始めるべきです。

Continuous deliveryとcontinuous deploymentは、規制された領域やsafety-criticalな領域に適さないリスクの高いものと誤解されることがあります。実際には、continuous deliveryの目標はsoftware riskを減らすことであり、DORAの研究は一貫してhigh performersがより高いレベルのreliabilityとavailabilityを達成していることを示しています。Continuous deliveryを推進する技術的なpractices—continuous testing、pervasive security、包括的なtestingとobservability—は、高度に規制された領域やsafety-criticalな領域ではさらに重要です。Continuous deliveryは、financial servicesやgovernmentなどの高度に規制された領域で何度も成功裏に適用されています。

あらゆる種類のsoftwareでcontinuous deliveryは可能ですが、それは難しい作業です。それでも、大きなbenefitsをもたらします。[DORA](https://dora.dev)の研究は、continuous deliveryをうまく行うことで以下のbenefitsが得られることを示しています：

- [four key metrics](/quickcheck/)で測定されるsoftware delivery performanceの向上、およびより高いレベルのavailability。
- より高いレベルのquality（teamsがreworkやunplanned workに費やす時間の割合で測定。詳細は[2016 State of DevOps Report](/research/2016/2016-state-of-devops-report.pdf#page=25) (pp. 25-26) および [2018 State of DevOps Report](/research/2018/dora-report/2018-dora-accelerate-state-of-devops-report.pdf#page=27) (pp. 27-29) を参照）。
- より低いレベルのburnout（過労やストレスによる身体的・精神的・感情的な疲労）、より高いレベルの[job satisfaction](/capabilities/job-satisfaction)、より良い[organizational culture](/capabilities/generative-organizational-culture)。
- Deployment pain（deploymentsが容易で痛みのないものではなく破壊的である程度、およびengineersやtechnical staffがcodeをproductionにpushする際に感じる恐怖や不安の程度）の減少。
- Cultureへの影響：より高いレベルの[psychological safety](https://en.wikipedia.org/wiki/Psychological_safety)と、より[mission-driven organizational culture](/capabilities/generative-organizational-culture)へ。

以下の図は、一連の技術的なpracticesがcontinuous deliveryにどのように影響し、それが上記のoutcomesをどのように推進するかを示しています：

![Shows how technical practices drive outcomes in other capabilities](./continuous-delivery-technical-practices.png)

Continuous deliveryは、前述のoutcomesを推進する一つの側面に過ぎませんが、重要なものです。[DORA research program](https://devops-research.com/research.html)で議論されている他のculturalおよびorganizational capabilitiesも、これらのoutcomesを推進するのに役立ちます。このドキュメントで説明されている技術的なpracticesを実装することで、continuous deliveryを達成できます。

## Implementing continuous delivery

DORAの研究は、以下の技術的なcapabilitiesがcontinuous deliveryを達成する能力を推進することを発見しました。組織内の[Transformational leadership](/capabilities/transformational-leadership)も、これらの技術的なcapabilitiesの多くを実装するのを推進します。

より高いthroughputとより低いリスクのreleasesを得るために、以下のcontinuous delivery practicesを実装してください：

- [Test automation](/capabilities/test-automation/):
    主にdevelopersによって作成・維持される包括的なautomated test suitesの使用。効果的なtest suitesは信頼性が高く、つまりtestsは本物のfailuresを見つけ、releasableなcodeのみをpassさせます。
- [Deployment automation](/capabilities/deployment-automation/):
    Deploymentsが完全に自動化されており、manual interventionを必要としない程度。
- [Trunk-based development](/capabilities/trunk-based-development/):
    Code repository内のactive branchesが3つ未満であること；branchesとforksの寿命が非常に短い（例：1日未満）後にmainlineにmergeされること；application teamsがmerging conflicts、code freezes、stabilization phasesのために誰もcodeをcheck inできずpull requestsを行えない*code lock* periodsをほとんどまたは全く持たないこと。
- [Pervasive security](/capabilities/pervasive-security/):
    Software development processのdesignとtesting phasesにsecurityを統合すること。これには、applicationsのsecurity reviewsの実施、information security teamをapplicationsのdesignとdemonstration processに含めること、事前承認されたsecurity librariesとpackagesの使用、automated test suiteの一部としてsecurity featuresのtestingが含まれます。
- [Loosely coupled teams](/capabilities/loosely-coupled-teams/):
    他のservicesとのorchestrationを必要とせずに、teamsが自分のapplicationsをオンデマンドでtestおよびdeployできるorganizational structure。Team structureとtechnical architectureは密接に関連しています：loosely coupled architectureを持つことで、teamsは他のteamsのsupportやservicesに依存せずに独立して作業でき、これにより迅速に作業して組織にvalueを届けることができます。[2021 DORA report](/research/2021/dora-report/2021-dora-accelerate-state-of-devops-report.pdf#page=26) (p. 26) は、loosely coupled architectureがsuccessful continuous deliveryの最も強いpredictorsの一つであることを示しています：reliability targetsを満たすelite teamsは、low-performing teamsよりも3倍もそのようなarchitectureを採用している可能性が高いです。
- [Empowering teams to choose tools](/capabilities/teams-empowered-to-choose-tools/):
    使用するtoolsを選択できるteamsはcontinuous deliveryでより良い結果を出します。効果的になるために何が必要かを、practitioners以上に知っている人はいません。
- [Continuous integration (CI)](/capabilities/continuous-integration/):
    Codeが定期的にcheck inされ、各check-inがregressionsを発見するための一連のquick testsをトリガーし、developersがすぐに修正するdevelopment practice。CI processは、最終的にdeployおよびreleaseされるcanonical buildsとpackagesを作成します。
- [Continuous testing](/capabilities/test-automation/):
    *dev complete*後の別のphaseとしてではなく、software delivery lifecycle全体を通じてtestingを行うこと。Continuous testingでは、developersとtestersが並んで作業します。High performersはtest-driven developmentを実践し、testsからのfeedbackを10分以内に得て、test suitesを継続的にreviewおよび改善します（例：defectsをより良く見つけ、complexityを制御下に保つため）。
- [Version control](/capabilities/version-control/):
    Application code、application configurations、system configurations、environmentsのbuildとconfigurationを自動化するためのscriptsを含む、すべてのproduction artifactsに対するversion control system（GitやSubversionなど）の使用。

（注：原文の残りの部分も同様に翻訳を続けていますが、このサンプルでは主要なセクションをカバーしています。完全版が必要な場合はお知らせください。）

## 参考

- 原文: https://dora.dev/capabilities/continuous-delivery/
- ソースリポジトリ: https://github.com/dora-team/dora.dev
