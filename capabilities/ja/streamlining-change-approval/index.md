---
title: "Streamlining change approval"
slug: streamlining-change-approval
core: true
date: 2023-03-22T11:02:58Z
updated: 2025-10-30
category: fast flow
draft: false
headline: "Heavyweight change-approval processesをpeer reviewにreplaceし、speedをsacrificingすることなくよりreliable、compliantなrelease processのbenefitsをgetする。"
summary: |
    ほとんどのIT organizationsは、internalとcustomer-facingの両方のIT servicesへのchangesのlife cycleをmanageするためのchange management processesを持っています。これらのprocessesはしばしばchangeのoperationalとsecurity risksをreduceするためのprimary controlsです。Change management processesはしばしばsystemを通じてchangesをpromoteするためにexternal reviewersまたはchange approval boards (CABs)によるapprovalsを含みます。

    私たちのresearchは、change advisory board (CAB)またはsenior managerなどのexternal bodyのapprovalをrequireするformal change management processesがsoftware delivery performanceにnegative impactを持っていることを示しています。さらに、よりformalなapproval processがlower change fail ratesにassociatedされているというhypothesisをsupportするevidenceを発見しませんでした。しかし、dataはより多くのapprovalsをintroducingすることがslower processとlarge batchesのless frequent releasesをresultsし、higher levels of riskにlikelyにassociatedされたproduction systemへのhigher impactを伴い、したがってhigher change fail ratesを伴うというhypothesisをsupportします。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/streamlining-change-approval/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/streamlining-change-approval/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

ほとんどのIT organizationsは、internalとcustomer-facingの両方のIT servicesへのchangesのlife cycleをmanageするためのchange management processesを持っています。これらのprocessesはしばしばchangeのoperationalとsecurity risksをreduceするためのprimary controlsです。

Change management processesはしばしばsystemを通じてchangesをpromoteするためにexternal reviewersまたはchange approval boards (CABs)によるapprovalsを含みます。

Compliance managersとsecurity managersは、すべてのchangesがappropriatelyにauthorizedされているというevidenceをtypicallyにrequireするcompliance requirementsをvalidateするためにchange management processesにrelyします。

[2019 State of DevOps Report](/research/2019/dora-report/)でpresentedされたDORAによるresearchは、change approvalsがdevelopment process中のpeer reviewを通じてbestにimplementedされ、software delivery life cycleのearlyにbad changesをdetect、prevent、およびcorrectするためのautomationによってsupplementedされることをfindsします。[Continuous testing](/capabilities/test-automation)、[continuous integration](/capabilities/continuous-integration)、および[comprehensive monitoring and observability](/capabilities/monitoring-and-observability)などのtechniquesはearlyでautomatedなdetection、visibility、およびfast feedbackをprovideします。

さらに、organizationsはexisting processをよりbetterにcommunicatingし、teamsがそれをefficientlyにnavigateするのをhelpingすることによってperformanceをimproveできます。Team membersがchange approval processのclear understandingを持っているとき、これはhigher performanceをdrivesします。

## How to implement a change approval process

Change approval processの2つのimportant goalsは、changesをmakingするriskをdecreasingすること、およびregulatory requirementsをsatisfyingすることです。1つのcommon regulatory requirementはsegregation of dutiesであり、それはchangesがauthor以外の誰かによってapprovedされなければならないことをstatesし、したがってno individualがprocessのend-to-end controlを持っていないことをensuringします。

Traditionally、これらのgoalsはchangeをproposingするteamのexternalな人々によるapprovalをinvolvingするheavyweight processを通じてmetされてきました：change advisory board (CAB)またはsenior manager。しかし、DORAのresearchはこれらのapproachesがsoftware delivery performanceにnegative impactを持っていることを示しています。さらに、よりformal、external review processがlower change fail ratesにassociatedされていたというhypothesisをsupportするevidenceはfoundされませんでした。

このようなheavyweight approachesはdelivery processをslow downする傾向があり、less frequentlyにlarger batchesのreleaseにつながり、higher levels of riskにlikelyにassociatedされたproduction systemへのhigher impactを伴い、したがってhigher change fail ratesを伴います。DORAのresearchはこのhypothesisがdataでsupportedされたことをfoundしました。

代わりに、teamsは以下をすべきです：

*   Segregation of dutiesのgoalをmeetするためにpeer reviewをuseし、reviews、comments、およびapprovalsをdevelopment processの一部としてteamの[development platform](/capabilities/code-maintainability)にcapturedします。
*   Bad changesをrapidlyにdetect、prevent、およびcorrectするために[continuous testing](/capabilities/test-automation)、[continuous integration](/capabilities/continuous-integration)、および[comprehensive monitoring and observability](/capabilities/monitoring-and-observability)をemployします。
*   Development platformをproductとしてtreatし、developersがchangesのimpactに関するfast feedbackをmultiple axes—security、performance、およびstability、ならびにdefectsを含む—でgetすることをeasyにします。

Goalはregular change management processをfastで...
