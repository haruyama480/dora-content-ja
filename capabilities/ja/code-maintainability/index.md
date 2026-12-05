---
title: "Code maintainability"
date: 2023-03-27T09:48:50+01:00
category: climate for learning
draft: false
core: true
headline: "Developersがcodeをfind、reuse、およびchangeすることをeasyにし、dependenciesをup-to-dateにkeepする。"
summary: "他の人々によってmaintainedされたcodeをchangeすること、codebaseでexamplesをfindすること、他の人々のcodeをreuseすること、およびcodeをbreakingすることなくdependenciesの新しいversionsをadd、upgrade、およびmigrateすることをdevelopersにとってeasyにするsystemsとtools。"
slug: "code-maintainability"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/code-maintainability/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/code-maintainability/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Buildするsystemsをrunするためには[a lot of code](https://www.businessinsider.com/how-many-lines-of-code-it-takes-to-run-different-software-2017-2)がtakesします：Android operating systemは12から15 million linesのcodeでrunsし、Googleのmonolithic code repositoryは1 billion lines以上のcodeをcontainsし、typical smartphone appは50,000 linesのcodeを持っています。

[DORA](https://dora.dev) researchからの2019 State of DevOps Reportは、teamsがcodeをeffectivelyにmaintainする能力が[continuous delivery](/capabilities/continuous-delivery)でのsuccessにpositivelyにcontributeするいくつかのtechnical practicesの1つであることを示しています。

Teamがcode maintainabilityでgood jobをdoingしている場合、以下はtrueです：

- Teamがcodebaseでexamplesをfindし、他の人々のcodeをreuseし、必要であれば他のteamsによってmaintainedされたcodeをchangeすることがeasyです。
- Teamがprojectに新しいdependenciesをaddし、dependencyの新しいversionにmigrateすることがeasyです。
- Teamのdependenciesはstableで、codeをrarelyにbreakします。

これらのfindingsは、whole organization's codebase全体でcodeをfind、reuse、およびchangeすることをdevelopersにとってeasyにすることのimportance、およびdependency managementをhelpするためのpracticesとtoolsをimplementingすることのimportanceをhighlightします。

Code maintainabilityはorganization-wide coordinationをrequiresするcapabilityです。なぜならそれは他のteamsのcodeをsearch、reuse、およびchangeできることにreliesするからです。Dependenciesをeffectivelyにmanagingすることは、large codebasesとlarge organizationsでworkingするときにpainのmajor sourceであることがよくあります。Dependenciesのproblemsをavoidするかcode changesのconsequencesをilluminateできるtoolingは、すべてのengineersのためのdesign decisionsとcode qualityをimproveでき、それがturnで彼らがfasterにworkし、よりstable、reliable softwareをcreateすることをenablesします。

## How to implement code maintainability

Implementationのtermsで、source code managementとdependency managementをseparatelyにdealingすることはworthですが、両方のconcernsにaddressするsolution（Googleによってusedされるmonolithic repositoryまたは*monorepo* patternなど）が可能です。

First、source code management。Codebaseの任意のpartにchangesをproposeすることをeveryoneがeasilyにfind、reuse、およびenableすることは以下をprovidesします：

-   **Faster delivery:** Softwareをquicklyにdeliverするために、teamsは互いのcodeをseeおよびpropose changesできる必要があります。これをpossibleな限りeasyにすることはorganization全体でknowledgeをtransferするのを助け、workをdoneするためにcodebaseの他のpartsにchangesをmakeする必要があるteamsをunblockするのを助けます。
-   **Higher levels of stability and availability:** Incidentのeventで、codebaseの任意のpartにchangesをrapidlyにfindおよびproposeできることがessentialです。
