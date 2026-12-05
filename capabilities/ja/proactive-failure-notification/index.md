---
title: "Proactive failure notification"
date: 2023-03-25T16:35:37Z
category: fast feedback
draft: false
headline: "Critical issuesをidentifyし、problemsが生じる前にactするためにproactive failure notificationsをsetする。"
summary: "Critical issuesをidentifyし、problemsが生じる前にactするためにproactive failure notificationsをsetする。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/proactive-failure-notification/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/proactive-failure-notification/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Proactive failure notificationは、monitored valuesがknown failure thresholdsにapproachするときにnotificationsをgeneratingするpracticeであり、systemがすでにfailedしたことをalertするのを待たない—またはworse、customersからapplicationまたはserviceがdownであることをfind outすることです。このapproachを使用して、issuesがseriousになるかusersにimpactをstartする前にidentifyおよびpotentially resolveできます。[2014 DORA](/research/2014/2014-state-of-devops-report.pdf) (PDF) researchは、proactive monitoringがsoftware delivery performanceのsignificant predictorであることを示しました。DORA researchによると、proactive notificationを使用するteamsはproblemsをquicklyにdiagnoseおよびsolveできます。Failuresが代わりにoperations teamのexternalなsourceによってprimarilyにreportedされる場合、network operations center (NOC)によって—またはworse、customersによって—internal monitoringではなく、performanceはsuffersします。

## How to implement proactive failure notification

**Use alerting rules.** Specific *alerting rules*を使用してfailure notificationsをgenerateすべきです。Alerting rulesはalertがgeneratedされるconditionsと、そのalertのためのnotification channelをdefineします。Alertsをgeneratingすることについてさらに読むには[Monitoring and observability](/capabilities/monitoring-and-observability)を参照してください。

**Use thresholds.** Alerting rulesは、real troubleをindicateするmonitorするmetricsのためのthresholdsを使用すべきです。Monitoring thresholdsはalerting rulesをtriggerし、metric levelsがthreshold valuesをcrossするときにnotificationsをgenerateします。

**Choose thresholds carefully.** Thresholdがactuallyにissueをpredictするときにのみalertsをgenerateするようにthresholdsをchooseします。つまり、arbitrarilyにvalueをselectしないでください。Generally、users-facing impactをcauseし始めるvalue levelsをidentifyし、そのvalueがcrossedされる前のあるpercentageでalert notificationをtriggerすべきです。

例えば、pagesのaverage response timeが、usersがfrustratedになりsupportをcallingし始めることを知っているthresholdの20%以内にあるときにalert notificationをtriggerすることをchooseするかもしれません。

**Hold incident post-mortems.** Incidentsに続いてpost-mortemsをholdするとき、incidentをpredictedできたindicatorsをdetermineし、将来それらをmonitorします。

**Plan a notification strategy.** Notificationがno actionをrequireするか、毎回same actionである場合、responseをautomateすべきです。また、eventsのためのnotificationsのvolumeをconsiderすべきです。Event中のnotificationsのdelugeはusefulではなくdistractingかもしれません。人々がlarge numberのalarmsにexposedされるとき、彼らはそれらにdesensitizedになる可能性があり（"alert fatigue"として知られるproblem）、longer response timesまたはmissed alarmsにつながります。Regularlyにnotificationsをreviewし、acted uponできないものをdeleteします。
