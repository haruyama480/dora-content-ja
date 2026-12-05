---
title: "Customer feedback"
date: 2023-03-24T12:54:18Z
category: fast feedback
draft: false
headline: "Customer feedbackをgatheringし、productとfeature designにそれをincorporatingすることによってより良いorganizational outcomesをdriveする。"
summary: "このcapabilityをdescribesするsummary（150-250 words）。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/customer-feedback/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/customer-feedback/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

Software projectsでは、developersはしばしばmonthsまたはyearsの間productsにworkし、sometimes multiple releasesのために、buildingしているfeaturesがactuallyにusersがproblemsをsolveするのをhelpingしているか、またはfeaturesがat allにusedされているかをvalidatingすることなく。

Customer feedbackは、[visibility of work in the value stream](/capabilities/visual-management)、[working in small batches](/capabilities/working-in-small-batches)、および[team experimentation](/capabilities/team-experimentation)を含むwider groupのcapabilitiesの一部であり、一緒に[lean approach to product management](https://books.google.com/books/about/Escaping_the_Build_Trap.html?id=PQ8dMQAACAAJ)をrepresentします。

これらのcapabilitiesが一緒にappliedされるとき、それらは以下をpredictするのを助けます：

- Delivery speed、stability、およびavailabilityのtermsでmeasuredされるsoftware delivery performance。
- Profitability、market share、およびproductivityのtermsでmeasuredされるorganizational performance。

DORA researchは[shows](/research/2016/2016-state-of-devops-report.pdf#page=35) (PDF) します。Teamsはそれらのcapabilitiesをutilizeし、また以下をdoするorganizationsでworkするときにhigher performanceをachieveします：

- Customer satisfaction metricsをregularlyにcollectする。
- Productとfeature qualityに関するcustomer feedbackをseek outおよびattendする。
- Productsとfeaturesをdesignするのを助けるためにこのfeedbackをuseする。

## How to implement customer feedback

Productをdevelopingしているとき、そのsuccessをgaugeするためのkey metricsをestablishすることが重要です。これらのmetricsは、real problemをsolvingしているか、solutionがsufficiently quicklyにadoptedされているか、およびusersがそれをcontinueしてuseしothersにrecommendするかをunderstandするのを助けます。これらのmetricsはcustomersがproductとinteractする方法からexplicitlyにderivedされなければなりません。これらのmetricsをusingすることは、customer feedbackをcarefullyにgatherおよびanalyzeすることをrequiresします。

Consumer-facing SaaS productsでpopularなmetricsの1つのsetはAARRRです：acquisition、activation、retention、referral、およびrevenue。（Orderはthemをpresentingしている人にdependingしてsometimes differentです。）これらはsometimes *pirate metrics*としてknownです。なぜならacronymはpiratesがtalkする方法とstereotypicallyにassociatedされたwordをspells outするからです。

Ideaは5つのkey metricsをlookし、themをimproveするためにcustomer experienceをiterateすることです：

-   **Acquisition**: Siteにcomeするusersのpercentageでaccountをcreateするもの。
-   **Activation**: Acquired usersのpercentageでaccountをactivateしserviceをuseするもの。
-   **Retention**: Activated usersのpercentageでserviceにreturnするもの。
-   **Referral**: Retained usersのpercentageで他のusersをserviceにreferするもの。
-   **Revenue**: Referring usersのpercentageでactuallyにserviceのためにmoneyをpayするもの。

これらのmetricsがbusinessまたはproductにsuitableでない場合、suitableなものをdiscoverし、それらのmetricsをregularlyにmonitorし、product strategyのkey driverとしてthemをuseすることがessentialです。

このarticleでdescribedされたapproachはexternal-facing productsのためだけではありません。それはorganizationの他のusersのためにbuiltされたinternal productsとservicesにequallyにappliesします。Internal toolsをbuildingすることはexactly same approachをrequiresします：buildingしているものがactuallyにtheir problemをsolvesすることをensureするためにreal usersとのearlyでfrequentなengagement。そうでなければ、誰もuseしないtoolsをbuildingおよびusingすることにend upするかもしれません。これはtoolsにworkする人々にとってdiscouragingであり、likeしないtoolsをuseしなければならない人々にとってfrustratingです。また、usersのためのpoor technology matchをbuildingすることにおけるcompanyのためのsignificant costsをrepresentsします。
