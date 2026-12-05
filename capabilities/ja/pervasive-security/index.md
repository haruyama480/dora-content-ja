---
title: "Pervasive security"
date: 2023-03-27T09:48:50+01:00
slug: pervasive-security
core: true
category: fast feedback
draft: false
headline: "Delivery speedをcompromisingすることなくsoftware development lifecycleにsecurityをbuildする。"
summary: |
    Software development processのdesignとtesting phasesにsecurityをintegratingすることによって、software delivery lifecycle (SDLC)のearlierにsecurity concernsをaddressする。このprocessには、applicationsのsecurity reviewsをconductingすること、applicationsのdesignとdemo processにinfosec teamをincludingすること、pre-approved security librariesとpackagesをusingすること、およびautomated test suiteの一部としてsecurity featuresをtestingすることが含まれます。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/pervasive-security/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/pervasive-security/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Securityはeveryoneのresponsibilityです。[2016 State of DevOps Report](/research/2016/2016-state-of-devops-report.pdf) (PDF) researchは、high-performing teamsがlow-performing teamsよりもsecurity issuesをremediatingすることに50 percent less timeをspendすることを示しています。Information security (InfoSec) objectivesをdaily workによりbetterにintegratingすることによって、teamsはhigher levelsのsoftware delivery performanceをachieveし、よりsecureなsystemsをbuildできます。このideaは*shifting left*としてもknownです。なぜならsecurity concernsを含むconcernsがsoftware development lifecycleのearlierにaddressedされるからです（つまり、left-to-right schedule diagramのleft）。

Software developmentでは、少なくともこれらの4つのactivitiesがあります：design、develop、test、およびrelease。Traditional software development cycleでは、testing（security testingを含む）はdevelopmentがcompleteした後にhappensします。これはtypicallyにteamがarchitectural flawsを含むsignificant problemsをdiscoversすることを意味し、それらはfixするのがexpensiveです。

Defectsがdiscoveredされた後、developersはcontributing factorsとそれらをfixする方法をfindしなければなりません。Complex production systemsでは、それは通常single causeではありません。代わりに、それはしばしばdefectをcauseするためにinteractするseriesのfactorsです。Security、performance、およびavailabilityをinvolvingするdefectsはremedyするのにexpensiveでtime-consumingです。それらはしばしばarchitectural changesをrequireします。Defectをfindし、solutionをdevelopし、fixをfullyにtestするためにrequiredされるtimeはunpredictableです。これはdelivery datesをfurtherにpush outできます。

Continuous deliveryはproduct全体を通じてqualityをbuildingするconceptをlean thinkingからborrowsします。W. Edwards Demingが[Fourteen Points for the Transformation of Management](https://deming.org/explore/fourteen-points?apartner=aarp)でsaysするように、"Cease dependence on inspection to achieve quality. Eliminate the need for inspection on a mass basis by building quality into the product in the first place." このmodelでは、純粋にphased approachをtakingするのではなく、developersはproduct lifecycle全体を通じて[work in small batches](/capabilities/working-in-small-batches)をdesignおよびdeliverするためにsecurityとtesting expertsとworkします。

[DORA](/research/2016/2016-state-of-devops-report.pdf) (PDF)からのresearchは、processのendでsecurity concernsをtestingする代わりにsecurityをeveryoneのdaily workの一部にmakingすることによってteamsがbetter outcomesをachieveできることを示しています。これはsecurity testingとcontrolsをdevelopment、QA、およびoperationsのdaily workにintegratingすることを意味します。Ideally、このworkの多くはautomatedされ、deployment pipelineにputできます。これらのactivitiesをautomatingすることによって、controlsがeffectivelyにoperatingしていることをdemonstrateするためのevidenceをon demandにgenerateできます。このinformationはauditors、assessors、およびvalue streamでworkingするanyone elseにusefulです。

## How to implement improved security quality

Security review processを"left"またはsoftware development lifecycleのearlierにshiftingすることはtraditional information security methodsからのいくつかのchangesをrequiresしますが、closer inspectionではtraditional software development methodsからのsignificant deviationではありません。

### Get InfoSec involved in software design

InfoSec teamはすべてのprojectsのdesign phaseにinvolvedされるべきです。Project designがbeginsするとき、security reviewはdesignをdevelopment stageにreleasingするためのgating factorとしてaddedできます。このreview processはdevelopment processのfundamental changeをrepresentするかもしれません。このchangeはdeveloper trainingをrequireするかもしれません。また、InfoSec teamのstaffをincreaseし、changeのためのorganizational supportをprovideすることをrequireするかもしれません。InfoSecをincludingすることはorganizationのchangeをrepresentするかもしれませんが、designに新しいstakeholdersをincludingすることは新しいconceptではなく、benefitsをconsideringするときにembracedされるべきです。

### Develop security-approved tools

InfoSec teamからのinputを含むpreapproved librariesとtoolsをdevelopersにprovidingすることはdeveloper codeをstandardizeするのをhelpできます。Standard codeをusingすることは...
