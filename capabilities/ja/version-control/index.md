---
title: "Version control"
slug: version-control
core: true
ai: true
date: 2023-03-27
updated: 2026-01-12
category: fast flow
draft: false
headline: "Version controlはreproducibilityとtraceabilityを保証し、AIがchangeのvelocityを加速させる中で重要なsafety netとして機能する。"
summary: "Application code、application configurations、system configurations、environmentsのbuildとconfigurationを自動化するためのscriptsを含む、すべてのproduction artifactsに対するversion control system（GitやSubversionなど）の使用。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/version-control/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/version-control/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Git、Subversion、Mercurialなどのversion control systemsは、filesを整理し、teamsとorganizations全体でそれらのcreation、controlled access、updating、deletionを調整するためのlogicalな手段を提供します。Version controlはautomationと密接に関連しています。実際、automationと[continuous integration](/capabilities/continuous-integration)は、automation自体のsource code、自動化されるconfiguration、および配布されるdataのためにこれらのfilesに依存しています。

> Researchは一貫して、version controlの包括的な使用がcontinuous deliveryを予測することを示しています。AIの時代では、このcapabilityはさらに強力です：強力なversion control practicesは、**AI adoptionのindividual effectivenessとteam performanceへのpositive impactを増幅します**。

Software deliveryを改善するために、teamsはsource code、testおよびdeployment scripts、infrastructureおよびapplication configuration information、および依存する多くのlibrariesとpackagesに対してversion controlを使用する必要があります。Version control systemでは、teamsはenvironmentsのcurrent（およびhistorical）stateをqueryできる必要があります。Version controlはまた、disaster recoveryやauditabilityなどの直接的なbenefitsを提供します。

特に、version controlは以下の重要なrequirementsを満たすのに役立ちます：

* **Reproducibility**。Teamsは任意のenvironmentを完全にautomatedな方法でprovisionでき、同じconfigurationから再現された新しいenvironmentがidenticalであることを知る必要があります。この目標を達成するためのprerequisiteは、environmentをprovisionするために必要なscriptsとconfiguration informationがsharedでaccessibleなsystemに格納されていることです。

* **Traceability**。Teamsは任意のenvironmentを選び、そのenvironmentを作成するために使用されたすべてのdependencyのversionsを迅速かつ正確に決定できるべきです。また、environmentの2つのversionsを比較し、それらの間で何がchangedしたかを見ることができるべきです。

これらのcapabilitiesはteamsにいくつかの重要なbenefitsを与えます：

* **Disaster recovery**。Environmentに何かがうまくいかない場合—例えば、hardware failureやsecurity breach—teamsはserviceをrestoreできるように、deterministicな時間でそのenvironmentをreproduceできる必要があります。

* **Auditability**。Delivery processのintegrityを実証するために、teamsはすべてのdeploymentからそれが由来するelements（それらのversionを含む）へのbackward pathを示すことができる必要があります。包括的なconfiguration managementとdeployment pipelinesの組み合わせを通じてこれを可能にします。

* **Higher quality**。Software delivery processは、development、testing、production environmentsが準備されるのを待つ長いdelaysの対象となることがよくあります。このpreparationがversion controlからautomaticallyに行われる場合、teamsはchangesのimpactに関するfeedbackをより迅速に得ることができ、teamsがsoftwareにqualityをbuildすることを可能にします。

* **Capacity management**。Teamsがenvironmentsにより多くのcapacityを追加したい場合、既存のserversのreproductionsを作成する能力がessentialです。このcapabilityは、現代のcloud-based distributed systemsのhorizontal scalingを可能にします。

* **Response to defects**。Teamsがcritical defectやsystemの一部のcomponentのvulnerabilityを発見した場合、できるだけ早くsoftwareの新しいversionをreleaseする必要があります。すべてのartifactsをversion controlに格納することは、teamsが以前にverifiedされたworking stateに迅速かつ確実にroll backできることを意味します。

Environmentsがより複雑でheterogeneousになるにつれて、これらの目標を達成することは次第に難しくなります。複雑なenterprise systemに対してperfectなreproducibilityとtraceabilityを達成することは不可能です（最低限、すべてのreal systemはstateを持っています）。したがって、configuration managementの重要な部分は、architecture、environments、processesを簡素化し、期待されるbenefitsを達成するために必要なinvestmentを減らすために作業することです。

## What's next

- 他のarticlesとresourcesへのlinksについては、[Google Cloud DevOps page](https://dora.dev)を参照してください。
- Version controlについてさらに学ぶには、関連するcapabilitiesを参照してください。
- 私たちのDevOps [research program](/)を探索してください。
- [DORA quick check](/quickcheck/)を受けて、industryの他の部分と比較してどこに立っているかを理解してください。
