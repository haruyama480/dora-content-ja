---
title: "Working in small batches"
date: 2023-03-24T12:54:18Z
category: fast flow
core: true
ai: true
updated: 2025-12-08
headline: "Small batchesでworkingすることによってshorter lead timesとfaster feedback loopsをcreateし、AIがdevelopmentをacceleratesするにつれてinstabilityのriskをcounteractingする。"
summary: "Small batchesでworkingすることによってshorter lead timesとfaster feedback loopsをcreateする。このcritical capabilityへのcommon obstaclesとそれらをovercomeする方法を学ぶ。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/working-in-small-batches/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/working-in-small-batches/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Working in small batchesはfeedback loopsが重要であるか、decisionsからquicklyにlearnしたい任意のdisciplineのessential principleです。Small batchesでworkingすることは、particular improvementがwantするeffectをhaveするlikelyであるかどうかに関するhypothesesをrapidlyにtestすることをallowsし、そうでない場合はcourse correctまたはassumptionsをrevisitすることをletsします。このarticleはorganizational transformationとprocess improvementを含む任意のtypeのchangeにappliesしますが、primarilyにsoftware deliveryにfocusesします。

Working in small batchesはlean product managementの一部です。[Visibility of work in the value stream](/capabilities/work-visibility-in-value-stream)、[team experimentation](/capabilities/team-experimentation)、および[visibility into customer feedback](/capabilities/customer-feedback)などのcapabilitiesとともに、working in small batchesはsoftware delivery performanceとorganizational performanceを予測します。

> In the era of generative AI, this capability has become even more critical. DORA research shows that working in small batches amplifies the positive impact of AI adoption on **product performance** and helps turn AI’s neutral effect on organizational friction into a net positive.

Workがlarge batchesでdoneされる1つのreasonは[the large fixed cost of handing off changes](/capabilities/streamlining-change-approval)のためです。Software developmentへのtraditional phased approachesでは、developmentからtestへのまたはtestからIT operationsへのhandoffsはwhole releasesからconsistします：tensまたはhundredsのpeopleからconsistingするteamsによるmonths worthのwork。このtraditional approachでは、changeに関するfeedbackをcollectingすることはweeksまたはmonthsをtakeできます。

対照的に、cross-functional teamsとlightweight approachesをutilizeするmodern practicesは、softwareがdevelopmentからtestとoperationsを通じてproductionにminutesのmatterでprogressすることをallowします。しかし、このrapid progressionはsmall batchesでcodeとworkingすることをrequiresします。

Working in small batchesは多くのbenefitsを持っています：

* それはchangesに関するfeedbackをgetするのにtakesするtimeをreducesし、problemsをtriageおよびremediateすることをeasierにします。
* それはefficiencyとmotivationをincreasesします。
* それはorganizationがsunk-cost fallacyにsuccumbingすることをpreventsします。
* それはAI adoptionのためのsafety netとしてactsします。AI adoptionはしばしばincreased [software delivery instability](/guides/dora-metrics/#instability)につながります。Working in small batchesはこのriskへのcritical countermeasureとしてactsし、AIからのincreased velocityがchaosではなくvalueにtranslatesすることをensuringします。

Small batches approachをfeatureとproduct levelでapplyできます。Illustrationとして、minimum viable product、またはMVPは、productとそのbusiness modelについてvalidated learningをenableするのにjust enough featuresを持つproductのprototypeです。

Continuous deliveryはworking in small batchesにbuilds uponし、version controlのevery changeをpossibleな限りearlyにgetすることをtriesします。Continuous deliveryのgoalはsoftware delivery processのeconomicsをchangeし、small batchesでworkingすることをviableにすることです。このapproachはteamsがworkをimproveできるようにfast、comprehensive feedbackをprovidesします。

## How to work in small batches

新しいfeaturesをplanするとき、independentlyにかつshort timeframesでcompletedできるwork unitsにthemをbreak downすることをtryします。各featureまたはbatch of workがagile conceptの[INVEST principle](https://wikipedia.org/wiki/INVEST_(mnemonic))にfollowすることをrecommendします：

* **Independent**。他のbatchesからpossibleな限りindependentなworkのbatchesをmakeし、teamsが任意のorderでthemにworkし、deployおよび...
