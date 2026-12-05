---
title: "Visual management"
date: 2023-03-25T16:35:37Z
category: fast flow
draft: false
headline: "Information sharingをpromoteし、teamがどこにいるかのcommon understandingをgetし、どのようにimproveするかを知るためのvisual managementのprinciplesについて学ぶ。"
summary: "Information sharingをpromoteし、teamがどこにいるかのcommon understandingをgetし、どのようにimproveするかを知るためのvisual managementのprinciplesについて学ぶ。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/visual-management/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/visual-management/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

[Lean development practices](https://wikipedia.org/wiki/Lean_software_development)をadoptingしているteamsにとってcommon practiceは、everybodyがそれをseeできるteam areasでprocessesについてのkey informationをdisplayすることです。Visual management boardsはoperational effectivenessのtermsでteamがどこにいるかのshared understandingをcreateできます。また、higher performanceへのpathのobstaclesをidentifyおよびremoveするのをhelpできます。

## How to implement visual management

Software deliveryのcontextでcommonなvisual displaysとdashboardsの多くのkindsがあります：

-   **Card walls, storyboards or Kanban boards**、physicalまたはvirtualのいずれかで、in-progress work itemsをrepresentするindex cardsを持つ。
-   **Dashboards or other visual indicators**、continuous integration systems with monitors or traffic lights to show whether the build is passing or failingなど。Effective visual displaysはteamがcurrently interested in addressingしているissuesにresponseしてteamsによってcreated、updated、およびperhaps discardedされます。
-   **Burn-up or burn-down charts**（例：cumulative flow diagrams）で、doneされているすべてのworkのcumulative statusをshowingします。これらはteamがcurrent backlogをcompleteするのにhow long it will takeをprojectすることをallowします。
-   **Deployment pipeline monitors**で、latest deployable buildが何であるか、およびpipelineのstagesがfailingしているかどうか（acceptance testsまたはperformance testsなど）をshowingします。
-   **Production telemetryをshowingするmonitors**、receivedされているrequestsのnumber、latency statistics、cumulative `404`と`500` errors、およびどのpagesがmost popularであるかなど。

[WIP limits](/capabilities/wip-limits)のuseとbusiness decisionsをmakeするためにproductionからのfeedbackをusingすることとcombinedされたとき、visual management displaysは[higher levels of delivery performance](/research/2015/2015-state-of-devops-report.pdf#page=15) (PDF)にcontributeできます。

## Common pitfalls with visual management

Visual management displaysの最もimportant characteristicsは、teamがinformationについてcaresし、act uponし、displayがhigher performanceへのobstaclesをidentifyおよびremoveするためにdaily work中にusedされることです。Visual managementをimplementingするときのcommon pitfallsには以下が含まれます：

-   **Teamのinvolvementなしにmetricsをselectingすること**。Teamsにhighly relevantでusefulなmetricsをshowするvisual displaysはmore oftenにusedされます。Additionally、teamsがgoalsをselectingすることにparticipatingすることによってvisual displaysにdisplayedされるmetricsにinputをhaveできる場合（例：some teamsは[use OKRs](/guides/how-to-transform/)）、彼らはそれらのgoalsへのprogressをdriveすることによりmotivatedされます。
-   **Complex、hard to understand、またはactionable informationをprovideしないdisplaysをcreatingすること**。High levels of modificationをallowするtoolsをusingするかfun to play withなdisplaysをcreateすることはeasyです。しかし、teamがwrong metricsでworkingしているか、implementするのにseveral monthsをtakesする場合、custom dashboardのlayoutsとcolorをchangingすることはhelpfulではありません。Whiteboardにdrawnされdailyにupdatedされたkey metricsまたはrough graphsはteamをinformedにkeepするためにjust as effectiveであり得ます。
-   **Visual displaysをevolvingしないこと**。Visual management toolsはteamsがright now facingしているissuesにaddressesするinformationをteamsにprovideすべきです。Teamsがsame contextでworkし、same challengesとobstaclesを持っていない限り、他のteamsのdisplaysをcopyすることは1つのteamをhelpしません。As a...
