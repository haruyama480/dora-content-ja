---
title: "Monitoring and observability"
date: 2023-03-25T16:35:37Z
slug: monitoring-and-observability
core: true
category: fast feedback
draft: false
headline: "Production systemsをunderstandおよびdebugするのをhelpするtoolingをbuildする方法を学ぶ。"
summary: "Monitoring and observability toolingはteamsがsystemsのhealthをunderstandすることをallowsします。Effective solutionsはteamsがpredefined metricsをmonitorすることをenableし、usersによってexperiencedされたsystem stateを含み、ならびにengineersがsystemsをinteractivelyにdebugし、emergeするpropertiesとpatternsをexploreすることをallowingします。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/monitoring-and-observability/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/monitoring-and-observability/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Good monitoringはhigh-performing teamsのstapleです。[DORA research](/research/2018/dora-report/2018-dora-accelerate-state-of-devops-report.pdf)は、comprehensive monitoring and observability solutionが、いくつかの他のtechnical practicesとともに、[continuous delivery](/capabilities/continuous-delivery)にpositivelyにcontributesすることを示しています。

DORAのresearchはこれらのtermsを以下のようにdefinedしました：

**Monitoring**はteamsがsystemsのstateをwatchおよびunderstandすることをallowsするtoolingまたはtechnical solutionです。Monitoringはpredefined setsのmetricsまたはlogsをgatheringすることにbasedしています。

**Observability**はteamsがsystemをactivelyにdebugすることをallowsするtoolingまたはtechnical solutionです。Observabilityはadvanceにdefinedされていないpropertiesとpatternsをexploringすることにbasedしています。

Monitoring and observabilityでgood jobをdoするために、teamsは以下を持っているべきです：

- Systemsのoverall healthに関するreporting（私のsystemsはfunctioningしていますか？私のsystemsはsufficient resourcesをavailableに持っていますか？）。
- Customersによってexperiencedされたsystem stateに関するreporting（私のcustomersは私のsystemがdownしていることをknowし、bad experienceを持っていますか？）。
- Key businessとsystems metricsのためのmonitoring。
- Productionでsystemsをunderstandおよびdebugするのをhelpするtooling。
- 以前にknowしていなかったthingsについてのinformationをfindするtooling（つまり、*unknown unknowns*をidentifyできます）。
- Production environmentのinfrastructure problemsをtrace、understand、およびdiagnoseするのをhelpするtoolsとdataへのaccess、services間のinteractionsを含む。

## How to implement monitoring and observability

Monitoring and observability solutionsは以下をdoするようにdesignedされています：

- Outageまたはservice degradationのleading indicatorsをprovideする。
- Outages、service degradations、bugs、およびunauthorized activityをdetectする。
- Outages、service degradations、bugs、およびunauthorized activityをdebugするのをhelpする。
- Capacity planningとbusiness purposesのためのlong-term trendsをidentifyする。
- Changesまたはadded functionalityのunexpected side effectsをexposeする。

すべてのcapabilitiesと同様に、toolをinstallingすることはobjectivesをachieveするのに十分ではありませんが、toolsはeffortをhelpまたはhinderできます。Monitoring systemsはorganization内のsingle individualまたはteamにconfinedされるべきではありません。すべてのdevelopersがmonitoringにproficientであることをempoweringすることはdata-driven decision makingのcultureをdevelopするのを助け、overall system debuggabilityをimprovesし、outagesをreducingします。

Effective implementation of monitoring andのいくつかのkeysがあります...
