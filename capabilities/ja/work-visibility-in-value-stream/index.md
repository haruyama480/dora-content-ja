---
title: "Visibility of work in the value stream"
date: 2023-03-24T12:54:18Z
category: fast feedback
draft: false
headline: "Higher performanceをdriveするためにideaからcustomer outcomeまでのworkのflowをunderstandおよびvisualizeする。"
summary: "Higher performanceをdriveするためにideaからcustomer outcomeまでのworkのflowをunderstandおよびvisualizeする。"
---

> **出典**: この記事は [DORA](https://dora.dev/capabilities/work-visibility-in-value-stream/) のコンテンツを基にしています。  
> 原文は [dora-team/dora.dev](https://github.com/dora-team/dora.dev) の `hugo/content/capabilities/work-visibility-in-value-stream/index.md` です（CC-BY-4.0）。  
> 専門用語は意図的に英語のままにしています。

*Visibility of work*は、teamsがbusinessからcustomersまでall the way throughのworkのflowのgood understandingを持っているextent、およびproductsとfeaturesのstatusを含むこのflowへのvisibilityを持っているかどうかをrepresentsします。Visibility of workはlean product managementをrepresentするwider groupのcapabilitiesの一部です。これらのcapabilitiesには[working in small batches](/capabilities/working-in-small-batches)、[team experimentation](/capabilities/team-experimentation)、および[visibility into customer feedback](/capabilities/customer-feedback)が含まれます。これらのcapabilitiesはsoftware delivery performanceとorganizational performance（profitability、market share、およびproductivityのtermsでmeasuredされる）の両方を予測します。

## How to implement work visibility

このcapabilityにproficientなteamsは以下のcharacteristicsを持っています：

- Teamはideaからcustomerまでのbusinessを通じて**how work moves**をunderstandします。Productsまたはfeaturesを含む。
- Teamは**flow of this work**へのvisibilityを持っています。
- Workのflow、そのcurrent stateを含む、は**visual displays**またはdashboardsにshownされます。
- Whole value stream全体のproduct development workの**flowについてのinformation**はreadily availableです。

### Use value stream mapping to understand how work flows

Productまたはfeature development value streamを通じてworkがmovesする方法をunderstandingすることはworkflowをimprovingするessential stepです。Useful techniqueは[*value stream mapping*](https://books.google.com/books/about/Value_Stream_Mapping_How_to_Visualize_Wo.html?id=ll7imAEACAAJ) (VSM)です。Product development value streamのevery partからのstakeholdersをgatheringすることによってvalue stream mapをcreateできます：business line、design、testing、QA、operations、およびsupport。Value streamを5から15 process blocksにbreakします。各blockで、performedされるactivityを、それをperformsするteamとともにrecordします。以下のdiagramにshownされるように：

![Value stream showing 9 stages from customer to product deployment.](./work-visibility-in-value-stream-9-stages.svg)

Source: [*Lean Enterprise*](https://www.oreilly.com/library/view/lean-enterprise/9781491946527/) (O'Reilly) by Jez Humble, Joanne Molesky, and Barry O'Reilly, 2014

Next、value stream内のworkのstateをanalyzeし、flowへのbarriersをdetermineするためのinformationをgatheringします。特に、各process blockのために、以下のkey metricsをmeasureします：

-   **Lead time**: Processがpiece of workをacceptsするpointから、そのworkをnext downstream processにhands offするpointまでのtime。
-   **Process time**: Personがそれをperformingするすべての必要なinformationを持っている場合にsingle item of workをcompleteするのにtakesするtime。
