---
title: "Platform engineering"
slug: platform-engineering
core: false
ai: true
date: 2025-12-08
updated: 2026-01-12
category: AI
draft: false
headline: "Platformは、AIのbenefitsがorganization全体でscaleすることをallowするautomated、secure pathwaysをprovidesします。"
summary: "Platform engineeringは、cloud-native eraでsoftware engineering organizationsのためのself-service capabilitiesをenableするtoolchainsとworkflowsをdesigningおよびbuildingするdisciplineです。Platform engineersは、applicationのentire lifecycleのoperational necessitiesをcoveringする'Internal Developer Platform'としてmost often referredされるintegrated productをprovideします。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/platform-engineering/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/platform-engineering/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Platform engineeringは、teams間のsocial interactionsとautomation、self-service、およびrepeatabilityのtechnical aspectsのintersectionにfocusedしたengineersがいるsociotechnical disciplineです。それはtoolchainsとworkflowsをdesigningおよびbuildingすることをinvolvesし、しばしば'Internal Developer Platform'と呼ばれ、shared、high-quality tools、services、および'golden paths'をprovideします。これはdevelopment teamsがapplicationsをsecurely、reliably、およびcompliantな方法でbuild、test、およびdeployすることをeasyにします。

Platformを単なるinfrastructure ticketsのcollectionとしてviewingするのではなく、それはdevelopersのためにspecificallyにdesignedされたinternal productとしてbestにunderstoodされます。[2025](/research/2025/dora-report/)までに、adoptionはnearly universalになり、organizationsの90%がinternal developer platformのuseをreportingし、76%がdedicated platform teamsをestablishingしました。そのprimary functionはunderlying complexityをabstract awayすることであり、teamsがinfrastructure、security、およびoperational hurdlesをnavigatingするのではなくuser valueをdeliveringすることにfocusすることをallowingします。

> When platform quality is high, the effect of AI adoption on organizational performance becomes **strong and positive**. Conversely, when platform quality is low, the effect of AI adoption on organizational performance is negligible.

## The AI angle

[DORA's 2025 research](/research/2025/dora-report/)のcentral themeは、**AIはamplifierである**ということです：それはorganizationのexisting strengthsをmagnifyしますが、そのdysfunctionsもです。

Organizationsがcurrently individual developersをAI toolsでequipすることにracingしている一方で、DORA dataはsignificant riskをrevealsします：individual productivity boostsはfrequentlyに"downstream disorder"にlostされます。Coding speedでのgainsはしばしばtesting、security reviews、およびcomplex deployment processesのbottlenecksによってswallowedされます。

High-quality internal platformはこのriskをmitigatesします。AIのためのessential distributionとgovernance layerとしてactingすることによって。それはAIのpotentialをsystemic organizational improvementsにturnするために必要なautomated、standardized、およびsecure pathwaysをprovidesします。AI-generated codeがconsistentlyにtested、secured、およびdeployedされることをensuringすることによって、platformはstabilityをsacrificingすることなくAIのspeedをharnessすることをorganizationにallowsします。

## How to implement quality internal platforms

Internal platformをimproveするために、organizationsはそれをtechnical projectとしてviewingすることを超えて、user-centric、product-centric approachをadoptしなければなりません。

### Adopt a product management mindset
Platformはinternal productであり、developersはそのcustomersです。Successful implementationはdeveloper experience (DevEx)にfocusするproduct managerをassigningし、developer needsのdeep understandingにbasedしたstrategic roadmapをcreatingすることをrequiresします。このworkはcritical user journeys—such as "spinning up a new service" or "debugging a production issue"—をmapping outすることによってdrivenされるべきであり、最もsignificantなpoints of frictionをidentifyおよびeliminateします。

### Proactively "shift down" cognitive load
Platformのprimary goalは、underlying complexityをabstracting awayすることによってdevelopersのcognitive loadをreduceすることです。DevelopersをKubernetes、cloud networking、またはsecurity policiesのexpertsになることをforcingする代わりに、platform engineersはこのcomplexityをplatform自体に"[shift down](https://cloud.google.com/blog/products/application-development/richard-seroter-on-shifting-down-vs-shifting-left)"すべきです。Simple、self-service "golden paths"をprovidingすることによって、platformはdevelopersがbestをdoすることにfocusすることをenablesします：user valueをdeliveringすること。[2024からのResearch](/research/2024/dora-report/)は、**developer independence**、enabling teamにrelyingすることなくtasksをperformする能力が、teamとindividual levelsの両方でproductivityの5% improvementをresultedしたことをhighlightsします。

### Start with a "minimum viable platform"
Organizationsはcomprehensive platformをall at onceにbuildするtemptationをavoidすべきです。代わりに、*most common* workflowのためのgolden pathをidentifyし、そのspecific journeyをdemonstrably betterにするためにjust enoughをbuildすべきです。このapproachはteamがvalueをquicklyにdeliverし、crucial feedbackをgatherし、future iterationsのためのmomentumをbuildすることをallowsします。
