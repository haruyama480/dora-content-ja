---
title: "Test data management"
date: 2023-03-27T09:48:50+01:00
slug: test-data-management
core: true
category: fast feedback
draft: false
headline: "Testingのためのfast、secure data accessをprovideするapproachesとともにtest dataをeffectivelyにmanagingするためのright strategiesをunderstandする。"
summary: "Test dataのmanagementはautomated testingのincreasingly importantな部分です。Effective practicesには、test suiteをrunするためのadequate dataを持っていること、必要なdataをon demandにacquireする能力、およびdataがrunできるtestsのnumberをlimitingしないことが含まれます。Teamsがpossibleな限り、automated testsをrunするために必要なtest dataのamountをminimizeすべきであることをcautionします。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/test-data-management/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/test-data-management/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

[Automated testing](/capabilities/test-automation)はmodern software delivery practicesのkey componentです。Comprehensive setのunit、integration、およびsystem testsをexecuteする能力は、appまたはserviceがexpectedされるようにbehavesし、productionにsafelyにdeployできることをverifyするためにessentialです。Testsがrealistic scenariosをvalidatingしていることをensureするために、testsにrealistic dataをsupplyすることがcriticalです。

Test dataは重要です。なぜならそれはmanualとautomated testsを含むtest suite全体のすべてのkindsのtestsによってrequiredされるからです。Good test dataはcommonまたはhigh value user journeysをvalidateし、edge casesをtestし、defectsをreproduceし、errorsをsimulateすることをletsします。

しかし、test dataをeffectivelyにuseおよびmanageすることはhardです。Test scopeの外でdefinedされたdataへのover-relianceはtestsをbrittleにし、maintenance costsをincreaseできます。External data sourcesへのdependenciesはdelaysをintroduceし、test performanceにimpactできます。Production dataをcopyingすることはsensitive informationをcontainするかもしれないためにriskをintroducesします。これらのchallengesにaddressするために、test dataをcarefullyかつstrategicallyにmanageする必要があります。

## How to implement test data management

[DORA](https://dora.dev)によってdoneされたanalysisは、successful teamsが以下のcore principlesでtest data managementにapproachすることを示しています：

- Adequate test dataはfull automated test suitesをrunするためにavailableです。
- Automated test suitesのためのtest dataはon demandにacquiredできます。
- Test dataはteamsがrunできるautomated testsをlimitまたはconstrainしません。

Test data management processesをimproveするために、すべてのdevelopment teamsでこれらのconditionsの各々をmeetするようにstriveします。これらのpracticesはまたoverall [test automation](/capabilities/test-automation)と[continuous integration](/capabilities/continuous-integration) capabilitiesにpositivelyにcontributeできます。

## Common pitfalls in test data management

Test dataをmanagingすることはhardです。以下のpitfallsはtest data managementでcommonです：

- Testingでのdataへのover-reliance。特に、unit testsはtestのexternalなdataまたはstateにdependすべきではありません。
- Relevantまたはimportant portionsをidentifyingするのではなく、production databaseのfull copyをusingすること。
- Sensitive dataをmaskingまたはhashingしないこと。
- Out of dateまたはもはやrelevantでないdataにrelyingすること。

## Ways to improve test data management

以下のpracticesはtest dataをよりeffectivelyかつefficientlyにuseするのをhelpできます：

1.  **Favor unit tests**。Unit testsは互いとtestedされているcodeを除くsystemの任意の他のpartからindependentであるべきです。Unit testsはexternal dataにdependすべきではありません。[Test automation pyramid](https://martinfowler.com/articles/practical-test-pyramid.html#TheTestPyramid)によってdefinedされるように、unit testsはtestsのmajorityをmake upすべきです。Well-designed codebaseに対してrunするwell-written unit testsはhigher-level testsよりもtriageするのがmuch easierでmaintainするのがcheaperです。Unit testsのcoverageをincreasingすることはexternal dataをconsumeするhigher-level testsへのrelianceをminimizeするのをhelpできます。

    ![Test automation pyramid.](test-automation-pyramid.svg)

1.  **Minimize reliance on test data**。Test dataはcarefulで...
