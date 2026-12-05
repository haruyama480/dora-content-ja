---
title: "Trunk-based development"
date: 2023-03-27T09:48:50+01:00
slug: trunk-based-development
core: false
category: fast flow
draft: false
headline: "Trunk-based development practicesでmerge-conflictの煩わしさを防ぐ。"
summary: |
    Code repository内のactive branchesの数を最小化すること；branchesとforksの寿命が非常に短い（例：1日未満）後に`main`にmergeされること；application teamsがmerging conflicts、code freezes、stabilization phasesのために誰もcodeをcheck inできずpull requestsを行えない"code lock" periodsをほとんどまたは全く持たないこと。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/trunk-based-development/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/trunk-based-development/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Developer teamsがversion controlを使って一緒に作業する主なパターンは2つあります。1つは*feature branches*を使用することです。ここでは、developerまたはdevelopersのグループが通常trunk（*main*または*mainline*とも呼ばれる）からbranchを作成し、buildingしているfeatureが完了するまでそのbranchで孤立して作業します。Teamがfeatureをready to goとみなしたとき、feature branchをtrunkにmergeします。

2つ目のパターンは*trunk-based development*として知られており、各developerが自分の[workをsmall batchesに分割](/capabilities/working-in-small-batches)し、そのworkを少なくとも1日に1回（潜在的に数回）trunkにmergeします。これらのアプローチの主な違いはscopeです。Feature branchesは通常複数のdevelopersを巻き込み、数日または数週間の作業を要します。対照的に、trunk-based developmentのbranchesは通常数時間を超えることはなく、多くのdevelopersが頻繁に個々のchangesをtrunkにmergeします。

以下の図は、典型的なtrunk-based developmentのtimelineを示しています：

![Timelines for versions 1.0 and 1.1, showing a bug fix merged from version 1.0 into the trunk for version 1.1.](trunk-based-development-typical-trunk-timeline.svg)

Trunk-based developmentでは、developersはcodeを直接trunkにpushします。Release branches—codeがrelease readyになったときのsnapshots—で行われたchangesは、通常可能な限り早くtrunkにmergeされます（下向きの矢印で示されています）。このアプローチでは、bug fixesをcherry pickしてreleasesにmergeしなければならない場合（上向きの矢印で示されています）がありますが、これらの場合はtrunkでの新しいfeaturesのdevelopmentほど頻繁ではありません。1日に複数回releasesが行われる場合、release branchesは全く必要ありません。なぜならchangesを直接trunkにpushしてそこからdeployできるからです。Trunk-basedアプローチの主なbenefitの1つは、merging eventsのcomplexityを減らし、より少ないdevelopment linesとsmallかつfrequentなmergesによってcodeをcurrentに保つことです。

対照的に、以下の図は典型的なnon-trunk-based development styleを示しています：

![Timelines for multiple long-lived branches, showing complex merge paths and many points at which merge conflicts can slow product release.](trunk-based-development-typical-non-trunk-timeline.svg)

このアプローチでは、developersはlong-lived branchesにchangesを行います。これらのchangesは、trunk-based developmentと比較してより大きくより複雑なmerge eventsを必要とします。このアプローチはまた、追加のstabilizing effortsと、softwareがworking stateを保つための"code lock"または"code freeze" periodsを必要とします。なぜならlarge mergesは頻繁にbugsやregressionsを導入するからです。その結果、post-merge codeを徹底的にtestし、しばしばbug fixesを行わなければなりません。

## How to implement trunk-based development

Trunk-based developmentは[continuous integration](/capabilities/continuous-integration)のためのrequired practiceです。Continuous integration (CI)は、trunk-based developmentの実践と、trunkへの各commit後に実行されるfast automated testsのsuiteの維持の組み合わせです。

Continuous integrationを使用するポイントは、small batches of codeを頻繁にintegrateすることで、長いintegrationとstabilization phasesを排除することです。このようにして、developersは自分が何をしているかをcommunicateしていることを保証し、integrationは他のdevelopersやtestersのためにsubstantial workを作成する可能性のあるbig mergesを排除します。

CI paradigmでは、developersはbuild processを*green*—つまりup and running—に保つ責任があります。これは、CI processが失敗した場合、developersは何をしているかを止めて問題をすぐに修正するか、数分で修正できない場合はchangeをrevertしなければならないことを意味します。

Trunk-based developmentを実践するには、developersがどのように[workをsmall batchesに分割する](/capabilities/working-in-small-batches)かを理解する必要があります。これはこの方法で作業することに慣れていないdevelopersにとってsignificant changeです。

[2016](/research/2016/2016-state-of-devops-report.pdf#page=31) (PDF) および [2017](/research/2017/2017-state-of-devops-report.pdf#page=40) (PDF) のDORAデータの分析は、teamsが以下のpracticesに従う場合、より高いレベルのsoftware delivery and operational performance (delivery speed, stability, and availability)を達成することを示しています：

- Applicationのcode repositoryに3つ以下のactive branchesを持つ。
- Branchesを少なくとも1日に1回trunkにmergeする。
- Code freezesを持たず、integration phasesを持たない。

## Common pitfalls

Trunk-based developmentのfull adoptionへの一般的なobstaclesには以下が含まれます：

- **An overly heavy code-review process**。多くのorganizationsは、changesがtrunkにmergeされる前に複数のapprovalsを必要とするheavyweight code review processを持っています。Code reviewがlaboriousで数時間または数日かかる場合、developersはsmall batchesで作業することを避け、代わりに多くのchangesをbatch upします。これは、reviewersがcomplexityのためにlarge code reviewsをprocrastinateするdownward spiralにつながります。

    その結果、merge requestsはしばしばlanguishします。なぜならdevelopersがそれらを避けるからです。Inspectionを通じてlarge changesのsystemへのimpactをreason aboutすることは難しいため、defectsはreviewersの注意を逃れる可能性が高く、trunk-based developmentのbenefitsは減少します。

- **Performing code reviews asynchronously**。Teamがpair programmingを実践している場合、codeはすでに2人目によってreviewされています。さらなるreviewsが必要な場合、それらはsynchronouslyに行われるべきです：developerがcodeをcommitする準備ができたとき、彼らはその場でteamの他の誰かにcodeをreviewするように頼むべきです。Asynchronous reviewを頼むべきではありません—例えば、toolにrequestをsubmitしてからreviewを待ちながら新しいtaskを始めること。Mergeが遅延するほど、merge conflictsとassociated issuesを作成する可能性が高くなります。Synchronous reviewsを実装するには、他のworkよりも互いのcodeのreviewを優先することについてteamのagreementが必要です。

- **Not running automated tests before committing code**。Trunkをworking stateに保つために、commit前にcode changesに対してtestsを実行することがessentialです。これはdeveloper workstationsで行うことができ、多くのtoolsはlocal changesに対してtestsをremotelyに実行し、passしたときにautomatically commitするfacilityも提供します。Developersがgreat deal of ceremonyなしにcodeをtrunkに入れることができると知っているとき、結果は理解しやすく、reviewしやすく、testしやすく、productionに早く移動できるsmall code changesになります。

## Ways to improve trunk-based development

以前の議論に基づいて、trunk-based developmentを改善するために実装できるpracticesは以下の通りです：

- **Develop in small batches**。Trunk-based developmentの最も重要なenablersの1つは、teamsがどのように[develop in small batches](/capabilities/working-in-small-batches)するかを学ぶことです。これにはdevelopment teamのためのtrainingとorganizational supportが必要です。
- **Perform synchronous code review**。以前議論したように、synchronous code reviewに移行するか、少なくともdevelopersがcode reviewを優先することを保証することは、changesがtrunkにmergeされるのに数時間または数日待つ必要がないことを保証するのに役立ちます。
- **Implement comprehensive automated testing**。包括的で意味のある[automated unit tests](/capabilities/test-automation)のsuiteを持っていることを確認し、これらがすべてのcommit前に実行されるようにします。例えば、GitHubを使用している場合、すべてのtestsがpassしたときにのみpull request mergesを許可するように[branchesをprotect](https://help.github.com/en/articles/about-protected-branches)できます。[Running builds with GitHub Checks](https://cloud.google.com/build/docs/run-builds-with-github-checks) tutorialは、[GitHub Checks](https://developer.github.com/v3/checks/)を[Cloud Build](https://cloud.google.com/build/)と統合する方法を示しています。
- **Have a fast build**。Buildとtest processは[数分](https://www.infoq.com/presentations/Crazy-Fast-Build-Times-or-When-10-Seconds-Starts-to-Make-You-Nervous/)で実行されるべきです。これを達成するのが難しいように見える場合、それはシステムの[architecture](/capabilities/loosely-coupled-teams)におけるimprovementの機会を示している可能性があります。
- **Create a core group of advocates and mentors**。Trunk-based developmentは多くのdevelopersにとってsubstantial changeであり、いくつかのresistanceを期待すべきです。多くのdevelopersはこの方法で作業することを想像できません。良いpracticeは、この方法で作業したことのあるdevelopersを見つけ、他のdevelopersをcoachさせることです。また、いくつかのteamsをtrunk-based styleで作業するようにshiftすることも重要です。これを行う1つの方法は、trunk-based developmentに経験のあるdevelopersのcritical massを集めて、少なくとも1つのteamがtrunk-based developmentに従うようにすることです。

## What's next

- 他のarticlesとresourcesへのlinksについては、[Google Cloud DevOps page](https://dora.dev)を参照してください。
- Continuous integrationについてさらに学ぶには、Martin Fowlerの[Software delivery guide](https://martinfowler.com/delivery.html)を参照してください。
- 私たちのDevOps [research program](/)を探索してください。
- [DORA quick check](/quickcheck/)を受けて、industryの他の部分と比較してどこに立っているかを理解してください。
