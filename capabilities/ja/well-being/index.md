---
draft: false
slug: well-being
title: "Well-being"
category: climate for learning
core: true
headline: Employee happinessとwork environmentへのfocusは、talentをretainするのを助けながらorganizational performanceを改善できる。
summary: |
    Well-beingはindividualsのhappinessとjob satisfactionのreflectionです。Increased well-beingはorganizational performanceとemployeesのjob tenureを予測します。DORAはdeployment pain、rework、およびburnoutのwell-beingへのimpactをstudyしました。

    **Deployment pain**は、engineersとtechnical staffがcodeをproductionにpushするときに感じるfearとanxietyのmeasureです。

    **Rework**はreactive unplanned workであり、任意のbreak/fix work、emergency software deploymentsとpatches、urgent audit documentation requestsへの対応などを含みます。

    **Burnout**はoverworkやstressによって引き起こされるphysical、mental、またはemotional exhaustionです。
date: 2023-03-25T16:35:37Z
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/well-being/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/well-being/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Well-beingはindividualsのhappinessとjob satisfactionのreflectionです。Increased well-beingはorganizational performanceとemployeesのjob tenureを予測します。DORAはdeployment pain、rework、およびburnoutのwell-beingへのimpactをstudyしました。

## Deployment pain
Deployment painは、engineersとtechnical staffがcodeをproductionにpushするときに感じるfearとanxietyのmeasureです。また、deploymentsがeasyでpain-freeなものではなくdisruptiveである程度をmeasureします。Deploymentsが最もpainfulなところでは、poorest software delivery performance、organizational performance、およびorganizational cultureを見つけます。

Teamsは[continuous delivery](/capabilities/continuous-delivery)を推進するtechnical practicesをimplementすることによってdeployment painを減らすことができます。別の言い方をすれば、speedとstabilityの両方でsoftwareをdeliverする能力を改善するtechnical practicesはまた、codeをproductionにpushすることに関連するstressとanxietyを減らします。

## Rework
Teamsがworkにqualityをbuildしているかどうかの1つのmeasureは、彼らがtimeをどのようにspendするかです。彼らは新しいfeaturesのdevelopingとsupporting infrastructureにeffortとenergyをdevotingすることにtimeをfocusできますか？それともteamsはproblemsのcorrecting、issuesのremediating、およびdefectsとcustomer-support workへのresponding（つまり、qualityがup frontにbuildされなかったために生じるissuesのfixing）にmost of their timeをspendしますか？このtimeを2つのcategoriesにconceptualizeします。最初のcategoryはproactiveまたはnew workであり、organizationsのためにvalueをcreateするためにstructuredでproductiveな方法でfeatures、tests、およびinfrastructureをdesign、create、およびworkすることができます。

2番目のcategoryはreactive unplanned work、またはreworkと呼ばれます。Unplanned workには任意のbreak/fix work、emergency software deploymentsとpatches、urgent audit documentation requestsへの対応などが含まれます。Reworkは最初に正しく行われなかったthingsをfixすることであり、change fail rateと同様に、qualityのproxy measureです。

[2016 State of DevOps survey](/research/2016/2016-state-of-devops-report.pdf)では、人々にreworkとunplanned work、および新しいfeaturesのdesigningとbuildingなどのnew workにspendしたtimeのpercentageについて尋ねました。High performersはtimeの49 percentをnew workに、21 percentをunplanned workまたはreworkにspendしたと報告しました。対照的に、low performersはtimeの38 percentをnew workに、27 percentをunplanned workまたはreworkにspendします。したがって、high performersはlow performersよりも29 percent多くnew workにtimeをspendし、22 percent少なくunplanned workとreworkにtimeをspendします。

[Continuous delivery](/capabilities/continuous-delivery)はstatistically significantな方法でunplanned workとreworkのlower levelsを予測し、continuous deliveryの背後にあるtechnical practicesをimplementすることがhigher qualityを推進することを示しています。

[2018 Accelerate State of DevOps survey](/research/2018/dora-report/2018-dora-accelerate-state-of-devops-report.pdf)では、respondentsにtimeをどのようにspendするかを尋ね、board全体でelite performersがdaysからmost value-add timeを得ており、すべてのgroupsの中でnon-value-add workをdoingすることにleast amount of timeをspendしていることを発見しました。続いてhigh performersとmedium performersです。Low performersはvalue-add vs. non-value-add timeの点ですべてのdimensionsでworstをdoingしています。

## What's next

- 他のarticlesとresourcesへのlinksについては、関連するcapabilitiesを参照してください。
- 私たちのDevOps [research program](/)を探索してください。
