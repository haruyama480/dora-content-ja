---
title: "Flexible infrastructure"
date: 2023-03-27T09:48:50+01:00
category: fast flow
draft: false
aliases:
    - /capabilities/cloud-infrastructure/
core: true
updated: 2026-06-18
headline: "より高いレベルのagility、availability、およびcost visibilityを達成できるように、cloud infrastructureを効果的にmanageする方法を知る。"
summary: |
    Infrastructure flexibilityは、organizationsがcloud computingをadoptするmotivationであることがよくあります。しかし、cloud providerの使用だけでは、desired agilityを達成するのに十分でない場合があります。DORAのresearchは、US National Institute of Standards and Technology (NIST)からの[a definition](https://csrc.nist.gov/pubs/sp/800/145/final)を使用して、cloud computingがorganizationにそのfull potential benefitを提供することを可能にする5つのessential characteristicsを確立します：

    - On-demand self-service
    - Broad network access
    - Resource pooling
    - Rapid elasticity
    - Measured service
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/flexible-infrastructure/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/flexible-infrastructure/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Flexible infrastructureは、teamsがhardware procurementやmanual provisioningによってbottleneckされることなく、changing business needsにrapidlyかつreliablyにadaptすることを可能にします。DORA researchは、flexible infrastructure（通常cloud computingを通じて達成される）を利用することが、continuous delivery、software delivery performance、およびoverall organizational successのkey driverであることを示しています。

Teamsが自分のenvironmentsをdynamicallyにprovisionおよびmanageできる場合、lead timesを減らし、failuresからより速くrecoverします。

## The business and technological impact

Infrastructure flexibilityは、top-line business outcomesのproven driverです。DORA findingsは、flexible cloud infrastructureをleveragingすることがoverall organizational performanceを直接増加させることを示しています。

> Flexible infrastructures lead to 30% higher organizational performance. ([Accelerate State of DevOps 2023](/research/2023/dora-report/))

AIがcode creationのpaceを加速させるにつれて、flexible infrastructureはcritical safety netになっています。AI toolsはindividual productivityとflowをsignificantlyに増加させますが、結果として生じるcode volumeのsurgeはdeployment pipelinesをseverelyにstrainし、software delivery stabilityとthroughputにnegativelyにimpactする可能性があります。Flexible、elastic infrastructureは、teamsがこのincreased volumeをabsorbし、AI-generated regressionsがproductionに達する前にcatchするためにautomated、on-demand test environmentsをspin upすることを可能にします。

## Flexible infrastructure defined

多くのorganizationsは、しばしばcloud computingの形でflexible technical infrastructureをseekします。しかし、それはcloud providerからinfrastructureを買う以上のものです。US National Institute of Standards and Technologies (NIST)は、cloud computing（public、private、またはhybridかにかかわらず）の5つのessential characteristicsを[定義します](https://csrc.nist.gov/pubs/sp/800/145/final)：

-   **On-demand self-service:** Consumersは、providerからのhuman interactionなしに、必要に応じてcomputing resourcesをprovisionできます。
-   **Broad network access:** Capabilitiesは、mobile phones、tablets、laptops、workstationsなどのdiverse platformsを通じてaccessできます。
-   **Resource pooling:** Provider resourcesはmulti-tenant modelでpooledされ、physicalおよびvirtual resourcesがon-demandでdynamicallyにassignedされます。Customerはcountry、state、またはdata centerなどのより高いレベルのabstractionでlocationをspecifyできます。
-   **Rapid elasticity:** Capabilitiesはelasticallyにprovisionおよびreleaseされ、on demandでrapidlyにoutwardまたはinwardにscaleでき、unlimitedに見え、いつでも任意のquantityでappropriatedできます。
-   **Measured service:** Cloud systemsは、storage、processing、bandwidth、active user accountsなどのserviceのtypeに基づいてresource useをautomaticallyにcontrol、optimize、およびreportします。

[2019 State of DevOps Report](/research/2019/dora-report/2019-dora-accelerate-state-of-devops-report.pdf)は、cloud technologiesをadoptしたとclaimする人々の29%のみが、上記で定義された5つのcharacteristicsすべてを満たしたことにagreeまたはstrongly agreeしたことを発見しました。2018と2019の両方で、DORAのresearchは、elite performersがlow performersよりも5つのessential cloud characteristicsすべてを満たした可能性が23倍以上高いことを発見しました。これは、cloud computing technologiesをadoptしたとclaimするteamsとexecutivesが、expected resultsをreapしていないことにfrustrationを表現する理由を説明するかもしれません。

Organizationsがinfrastructureをmanageするためにtraditional data center practicesとprocessesをcontinueして使用する場合、expected benefitsを達成できません。DORAのresearchによると、これには以下が含まれます：

- Improved software delivery performance: faster throughputとhigher levels of stability
- Better service availability

（注：残りのセクションも同様の方針で翻訳を継続中です。）
