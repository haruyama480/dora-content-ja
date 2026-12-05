---
title: "Work in process limits"
date: 2023-03-25T16:35:37Z
category: fast flow
draft: false
headline: "Workをprioritizeし、人々がworkingしているthingsのamountをlimitし、small numberのhigh-priority tasksをdoneすることにfocusする。"
summary: "Workをprioritizeし、人々がworkingしているthingsのamountをlimitし、small numberのhigh-priority tasksをdoneすることにfocusする。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/wip-limits/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/wip-limits/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Too much workとそれをdoするtoo few peopleにfacedしたとき、rookie managersはthroughputをincreasingするhopeでmultiple tasksにpeopleをassignします。Unfortunately、結果はtasksがdoneになるのにlongerをtakeし、processでteamがburns outすることです。

代わりに、以下をdoすべきです：

- Workをprioritizeする
- 人々がworkするhow muchをlimitする
- Small numberのhigh-priority tasksをcompletingすることにfocusする

Manufacturing sectorはwork in process (WIP)のamountをlimitingするlong historyを持っています。Factoriesはlarge amountsのinventoryをholdしません。代わりに、customerがproductをordersするとき、partsはin-houseでon-demandにmadeされるか、neededにupstream suppliersからpulledされ、companyはその後just in timeにproductをassemblesします。このprocessをcorrectlyにimplementするとき、shorter lead times、higher quality、lower costs、およびless wasteでend upします。

## How to implement work in process limits

**Use a storyboard.** Technologyでは、inventoryはinvisibleです。Piles of workやworkのprogressionをseeできるassembly lineのあるshop floorはありません。Inventoryをseeするsimpleな方法は、teamがdoingしているすべてのworkをindex cardsにwriteし、boardにthemをstickすることです。Agile methodsでは、これは_storyboard_をcreatingすることと呼ばれます。

以下のsample storyboardはmultiple functions（analysis、development、testing、operations）をspansし、single productのためのすべてのworkをshowsします。

![image](wip-1.png)

*(Source: "Kanban for Ops" board game, Dominica DeGrandis 2013")*

Storyboardsのcommon practiceは、cardがworked onされたevery dayのためにcardにdotをinkすることです。Teamはどのworkがblockedされているか、またはshouldよりもlongerをtakingしているかをeasilyにseeできます。

**Specify limits.** Board上の各columnのために、WIP limit、またはそのcolumnに一度にhow many cardsがいることができるかをspecifyします。WIP limitがreachedされた後、それ以上のcardsをcolumnにaddedできず、teamはprevious columnからhighest priority oneをpullingする前にcardがnext columnにmoveするのをwaitしなければなりません。

WIP limitsをimposingし、このpull-based processにfollowingすることによってのみ、actuallyにKanban boardをcreateします。

**Determine WIP limits by team capacity.** 例えば、4 pairsのdevelopersがいる場合、"in development" columnに4 cards以上をallowしないでください。

**Stick to the limits.** WIP limitsはteamsがidleにsittingし、他のtasksがcompletedされるのをwaitingすることにresultできます。このpointでWIP limitsをincreaseしないでください。代わりに、これらのdelaysにcontributingするfactorsにaddressするためにprocessesをimproveするようにworkします。例えば、workをtestするためのenvironmentをwaitingしている場合、environmentsをpreparesするteamがprocessをimproveまたはstreamlineするのをhelpすることをofferするかもしれません。

## Common pitfalls with work in process limits

WIP limitsをimplementingするorganizationsはしばしば以下のpitfallsにencounterします：

-   **Not counting invisible work.** Teamがresponsibleであるworkのportionだけでなく、ideaからcustomerまでのwhole value streamをvisualizeすることが重要です。これをdoingすることなしでは、actual bottlenecksをseeすることはimpossibleであり、workのflowへのactually significant constraintsではないproblemsにaddressすることにend upします。（これはlocal optimumsとしても知られています。）
-   **Setting WIP limits that are much too big.** WIP limitsがtoo bigでないことをsureにしてください。Teamがmultiple tasksまたはprojectsの間でtimeをsplittingしている場合、それはWIP limitsがtoo highであるというgood signです。
-   **Relaxing WIP limits.** 人々がidleであるときにWIP limitsをrelaxしないでください。代わりに、それらの人々はvalue streamの他のpartsでhelpingすべきです。
