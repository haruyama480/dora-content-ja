---
title: "Monitoring systems to inform business decisions"
date: 2023-03-25T16:35:37Z
category: fast feedback
draft: false
headline: "Infrastructure platforms、middleware、およびapplication tier全体でmonitoringをimproveし、developersにfast feedbackをprovideできるようにする。"
summary: "Infrastructure platforms、middleware、およびapplication tier全体でmonitoringをimproveし、developersにfast feedbackをprovideできるようにする。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/monitoring-systems/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/monitoring-systems/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Monitoringは、business decisionsをguideするためにapplicationsとinfrastructureをtrackするためにinformationをcollecting、analyzing、およびusingするprocessです。Monitoringはkey capabilityです。なぜならそれはsystemsとworkへのinsightをgivesするからです。Properlyにimplementedされた場合、monitoringはまたrapid feedbackをgivesするので、software development lifecycleのearlyにproblemsをquicklyにfindおよびfixできます。

Monitoringはまた、software developmentとdelivery pipelineの他のareasの人々、およびbusinessの他のpartsにsystemsについてのinformationをcommunicateするのを助けます。Operationsでdownstreamにacquiredされたknowledgeは、developmentやproduct managementなどのupstream teamsにintegratedされるかもしれません。例えば、data storeとしてNoSQL databaseを使用するhighly scalable applicationをoperatingすることからgainedされたknowledgeは、similar applicationをbuildするときにdevelopersのためのvaluable informationになり得ます。

このknowledge transferは、production issue、deployment error、またはcustomer usage patternsからstemするかどうかにかかわらず、teamsがlearningsをquicklyにidentifyすることをallowsします。その後、これらのlearningsをorganization全体でshareして、人々とsystemsがimproveするのを助けることができます。

## How to implement monitoring

以下のelementsはeffective monitoringのkeyです：

- Value chain全体のkey areasからのdataのcollecting、application performanceとinfrastructureを含む。
- Business decisionsをmakeするためにcollected dataをusingすること。

### Collecting data

Dataをよりeffectivelyにcollectするために、development work、testing、QA、およびIT operationsへのvisibilityをgiveするmonitoring solutionsをimplementすべきです。Homegrown servicesまたはmanaged servicesのいずれかとして。Functionとbusinessにappropriateなmetricsをchooseすることをsureにしてください。

### Using data to make business decisions

Collected dataをtransformおよびvisualizeするとき、それをdifferent audiencesにaccessibleにし、彼らがdecisionsをmakeするのを助けます。例えば、operations dataをupstreamにshareしたいかもしれません。また、このdataをreportsとbriefingsにappropriateにintegrateし、informed business decisionsをmakeするためにmeetingsでそれをuseできます。この場合、*appropriate*はrelevant、timely、accurate、およびeasy to understandを意味します。

これらのmeetingsで、dataにfamiliarでない人々がそれがdiscussionにどのようにpertainsし、makeされるdecisionsをどのようにinformできるかをunderstandするのを助けるために、contextもprovideすることをsureにしてください。例えば、以下のquestionsにanswerする方法を知りたいかもしれません：

- これらのvaluesはrelativelyにhighまたはlowですか？
- それらはexpectedですか？
- Changesをanticipateしますか？
- このdataはhistorical reportsとどのようにdifferentですか？
- Technologyまたはinfrastructureがinterestingまたはnon-obviousな方法でnumbersにimpactしましたか？

## Common pitfalls in monitoring

以下のpitfallsはmonitoring systemsのときにcommonです：

-   **Monitoring reactively**。例えば、systemがdownしたときにのみalertedされるが、systemがcritical thresholdsにapproachesするときにalertするのを助けるためにmonitoring dataをusingしないこと。

-   **Monitoring too small a scope**。例えば、full software developmentとdelivery pipelineではなく1つまたは2つのareasをmonitoringすること。このpitfallはmetricsをhighlightsし、measuredされるareasのみにfocusingし、それはmonitorするoptimal areasではないかもしれません。

-   **Focusing on local optimizations**。例えば、broader infrastructureがsame improvementからbenefitできるかどうかをevaluatingすることなく、1つのserviceのstorage needsのためのresponse timeをreducingすることにfocusingすること。

-   **Monitoring everything**。Systemのeverythingについてdataをcollectingおよびreportingすることによって、over-alertingまたはdataにdrowningするriskをrunします。Monitoringへのthoughtful approachはkey areasにattentionをdrawするのを助けることができます。
