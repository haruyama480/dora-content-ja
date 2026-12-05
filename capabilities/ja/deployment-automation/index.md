---
title: "Deployment automation"
date: 2023-03-27T09:48:50+01:00
slug: deployment-automation
core: true
category: fast flow
draft: false
headline: "Deployment automationとrelease processでのmanual interventionをreducingするためのbest practicesとapproaches。"
summary: "Deploymentsがfully automatedであり、manual interventionをrequireしない程度。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/deployment-automation/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/deployment-automation/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Deployment automationは、buttonのpushでsoftwareをtestingとproduction environmentsにdeployすることをenablesするものです。Automationはproduction deploymentsのriskをreduceするためにessentialです。また、changesの後できるだけ早くcomprehensive testingをteamsがdoすることをallowingすることによってsoftwareのqualityに関するfast feedbackをprovidingするためにもessentialです。

Automated deployment processは以下のinputsを持っています：

- Continuous integration (CI) processによってcreatedされたpackages（これらのpackagesはproductionを含む任意のenvironmentにdeployableであるべきです）。
- Environmentをconfigureし、packagesをdeployし、deployment test（*smoke test*としてsometimes known）をperformするためのscripts。
- Environment-specific configuration information。

Scriptsとconfiguration informationをversion controlにstoreすることをrecommendします。Deployment processはartifact repository（例：[Artifact Registry](https://cloud.google.com/artifact-registry)、[Nexus](https://www.sonatype.com/nexus-repository-sonatype)、[Artifactory](https://jfrog.com/artifactory/)、またはCI toolのbuilt-in repository）からpackagesをdownloadすべきです。

Scriptsは通常以下のtasksをperformします：

1. Target environmentをprepareする。おそらく必要なsoftwareをinstallingおよびconfiguringすることによって、またはGoogle Cloudなどのcloud providerのpre-prepared imageからvirtual hostをstarting upすることによって。
2. Packagesをdeployする。
3. Database migration scriptsをrunningするなどの任意のdeployment-related tasksをperformする。
4. 任意のrequired configurationをperformする。
5. 任意の必要なexternal servicesがreachableであり、systemがfunctioningであることをmake sureするためにdeployment testをperformする。

## How to implement deployment automation

Automated deployment processをdesignするとき、これらのbest practicesにfollowすることをrecommendします：

-   **Productionを含むevery environmentのためにsame deployment processをuseする。** このruleは、productionにdeployするためにそれをuseする前にdeployment processをmany times testすることをensureするのに役立ちます。
-   **必要なcredentialsを持つanyoneがfully automated fashionでon demandに任意のenvironmentにartifactの任意のversionをdeployすることをallowする。** Ticketをcreateし、誰かがenvironmentをprepareするのをwaitしなければならない場合、fully automated deployment processを持っていません。
-   **Every environmentのためにsame packagesをuseする。** このruleは、environment-specific configurationをpackagesからseparateにkeepすべきであることを意味します。そうすれば、productionにdeployingしているpackagesがtestedしたものと同じであることをknowします。
-   **Version controlにstoredされたinformationから任意のenvironmentのstateをrecreateすることをpossibleにする。** このruleは、deploymentsがrepeatableであり、disaster recovery scenarioのeventでproductionのstateをdeterministicな方法でrestoreできることをensureするのに役立ちます。

Ideally、deploymentsをautonomouslyにmakeするためにuseできるtoolを持ち、各environmentにcurrentlyいるbuildsをrecordsし、audit purposesのためにdeployment processのoutputをrecordsします。多くのCI toolsはこのようなfeaturesを持っています。

## Common pitfalls in deployment automation

Deployment processをautomateするとき、以下のpitfallsにfaceします：

- Existing processのcomplexity。
- Services間のdependencies。
- Automationのためにdesignedされていないcomponents。
- Teams間のpoor collaboration。

### Complexity

最初のpitfallはcomplexityです。Complex、fragile manual processをautomatingすることはcomplex、fragile automated processをproducesします。まずdeployabilityのためにre-architectする必要があります。これはdeployment scriptをpossibleな限りsimpleにし、complexityをapplication codeとinfrastructure platformにpushingすることを意味します。Deployment failure modesをlookし、services、components、infrastructure platform、およびmonitoringをよりsmartにすることによってそれらをavoidする方法をaskします。[App Engine](https://cloud.google.com/appengine)、[Cloud Run](https://cloud.google.com/run)、または[Pivotal Cloud Foundry](https://cloud.google.com/migrate/kf/docs/2.11/concepts/compare-services)などのplatform-as-a-serviceでrunningするcloud-native applicationsは、通常single commandをrunningすることによってdeployでき、deployment scriptingが全くrequiredされません：これはideal processです。

Reliable deployment processの2つのimportant propertiesがあります。First、deployment processのindividual stepsは、possibleなgreatest extentでidempotentであるべきであり、neededなだけmany times repeatできます。
