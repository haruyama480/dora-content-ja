---
title: "Test automation"
slug: test-automation
core: true
date: 2023-03-27T09:48:50+01:00
updated: 2025-07-17
category: fast feedback
draft: false
headline: "Reliable automated test suitesをbuildingし、software delivery lifecycle全体を通じてすべてのkindsのtestingをperformingすることによってsoftware qualityをimproveする。"
summary: |
    "Dev complete"後のseparate phaseとしてではなく、software delivery lifecycle全体を通じてtestする。Continuous testingでは、developersとtestersはside by sideでworkします。High performersはtest-driven developmentをpracticeし、testsからのfeedbackをten minutes未満でgetし、test suitesをcontinuouslyにreviewおよびimproveします（例：defectsをよりbetterにfindし、complexityをcontrol下にkeepするため）。
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/test-automation/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/test-automation/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Softwareにqualityをbuildingするkeyは、software delivery lifecycle全体を通じてchangesのimpactに関するfast feedbackをgettingすることです。Traditionally、teamsはsystemsのcorrectnessをverifyするためにmanual testingとcode inspectionにreliedしました。これらのinspectionsとtestsはtypicallyに"dev complete"後のseparate phaseでoccurredしました。このapproachは以下のdrawbacksを持っています：

* Manual regression testingはexecuteするのにtime-consumingでperformするのにexpensiveであり、processのbottleneckにします。Softwareはfrequentlyにreleasedできず、developersはquick feedbackをgetできません。
* Manual testsとinspectionsはreliableではありません。なぜなら人々はmanual regression testsのようなrepetitive tasksでpoorであり、inspectionを通じてcomplex software systemへのchangesのimpactをpredictすることはhardだからです。
* Softwareが"dev complete"になると、developersはchangesに関するfeedbackをgetするのにlong timeをwaitしなければなりません。これは通常defectsをtriageしthemをfixするためのsubstantial workにresultsします。Performance、security、およびreliability problemsはしばしばこのstageでdiscoveredされたときにeven more expensiveにaddressするdesign changesをrequireします。
* Long feedback cyclesはまたdevelopersがquality codeをbuildする方法をlearnすることをharderにします。そしてschedule pressure下でdevelopment teamsはsometimes qualityを"somebody else's problem"としてtreatできます。
* Developersがown codeをtestingすることにresponsibleでないとき、彼らがtestable codeをwriteする方法をlearnすることはhardです。
* Time overにevolveするsystemsのために、test documentationをup to dateにkeepingすることはconsiderable effortをrequiresします。

代わりに、teamsは以下をすべきです：

* Software delivery lifecycle全体を通じてすべてのtypesのtestingをcontinuouslyにperformする。
* Fast、reliable suitesのautomated testsをcreateおよびcurateし、それらは[continuous delivery pipelines](https://continuousdelivery.com/implementing/patterns/#the-deployment-pipeline)の一部としてrunされます。

これはteamsがhigh quality softwareをよりfasterにbuild（およびbuildする方法をlearn）するのをhelpするだけでなく、DORAのresearchはそれがimproved software stability、reduced team burnout、およびlower deployment painをdrivesすることも示しています。

## How to implement automated testing

Softwareにqualityをbuildするために、development underのsystemのfunctionalityとarchitectureをvalidateするためにdelivery process全体を通じてautomatedとmanual testsの両方をcontinuallyにrunしなければなりません。このdisciplineはorganizationalとtechnical componentの両方を持っています。Organizationally、DORAのresearchはteamsが以下のときにbetterをdoすることをfindsします：

* Software developmentとdelivery process全体を通じてtestersがdevelopersとalongsideにworkすることをallowする。（Note that "tester" is a role, not...
