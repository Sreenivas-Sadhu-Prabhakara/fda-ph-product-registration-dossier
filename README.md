# FDA-PH Product Registration Dossier

A free, single-binary tool for Philippine processed-food micro-manufacturers. It screens each product, lists the exact document pack for an FDA **licence to operate (LTO)** and each product's **certificate of product registration (CPR)**, estimates the fees at your own schedule, and tracks the LTO-then-CPR stages with reminders.

Part of **[Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/)** — open-source tools for micro and small businesses in India and the Philippines. Explainer: <https://sreenivas-sadhu-prabhakara.github.io/fda-ph-product-registration-dossier/>

## What it does

- **Product classifier.** A short questionnaire — kind of product, storage, hermetic seal, acidification, measured pH and water activity, fortification staple, organic or nutrition/health claims, meat content — gives a lower, medium or higher *screening* tier with its reasons in words, and the flags that add documents. Fresh produce and fresh meat are flagged as outside FDA processed-food registration (RA 10611).
- **The exact pack.** The LTO pack follows the entity (DTI / SEC / CDA) and the activity (manufacturer, repacker, trader, importer, distributor). Each CPR pack follows the product's screening. Every item shows its basis and a *notarize — confirm* marker where it is usually notarized; you mark it pending, ready or not applicable and note where the paper is kept.
- **Fee estimate.** For applications not yet filed, at your fee schedule: LTO, CPR × variants by tier, a per-payment surcharge with its floor, and your other costs. Integer centavos throughout.
- **LTO-then-CPR tracker.** Stages not started → preparing → filed → under evaluation → deficiency → approved, for the LTO and each CPR. It refuses to record a filing while required documents are pending, and a CPR filing before the LTO is approved or after it expired. Reminders: follow-up after a quiet spell, deficiency response deadlines, expiry tiers, a CPR on record while the LTO has lapsed. A timeline projects each product's approval date.

Worked example (1 March 2027, nothing filed, default planning settings):

```
LTO                   file by 2027-03-31   approved by 2027-05-30
Banana chips   low    file by 2027-05-30   approved by 2027-06-29   (waits on the LTO)
Adobo in can   high   file by 2027-05-30   approved by 2027-09-27   (low-acid canned food)
```

## Who it's for

Philippine packaged and processed-food micro-manufacturers — and repackers, traders with toll manufacturers, small importers — who do their own FDA filings and want to know the pack, the order and the timeline without paying a fixer.

## The named rules it implements

| Rule | Instrument | Where in the tool |
| --- | --- | --- |
| Food establishment licensing and processed-food registration; CPR filed under a valid LTO | FDA Administrative Order No. 2014-0029 | LTO and CPR packs; CPR filing gate |
| Labelling of prepackaged food | FDA Administrative Order No. 2014-0030 | CPR label item, claims and supplement items |
| Current good manufacturing practice for food | Administrative Order No. 153, s. 2004 | GMP item for manufacturers and repackers |
| An establishment operates under a valid LTO | Food and Drug Administration Act of 2009 (RA 9711) | Lapsed-LTO reminder |
| Fresh, primary food sits with Department of Agriculture agencies | Food Safety Act of 2013 (RA 10611) | Classifier "outside" result |
| Mandatory fortification of rice, wheat flour, refined sugar, cooking oil | Philippine Food Fortification Act of 2000 (RA 8976) | Fortification item |
| Salt iodization | ASIN Law (RA 8172) | Iodization item |
| Breastmilk substitutes | Milk Code (Executive Order No. 51) | Infant-food item |
| Organic claims need certification | Organic Agriculture Act of 2010 (RA 10068) | Organic item |
| Processing times published in a Citizen's Charter | Ease of Doing Business Act (RA 11032) | Planning-settings guidance only |
| Low-acid / acidified boundaries pH 4.6, water activity 0.85 | International food-safety practice (botulinum hurdles) | Classifier tiers |

## Install and run

Go 1.25 or later, standard library only.

```sh
go build -o fda-ph-product-registration-dossier .
./fda-ph-product-registration-dossier            # then open http://127.0.0.1:8080/
./fda-ph-product-registration-dossier -addr 127.0.0.1:8137 -data ~/fda-dossier.json
```

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on; loopback only. |
| `-data` | `./fda-ph-product-registration-dossier-data.json` | The local data file. |

Checks: `gofmt -l .` (empty), `go vet ./...`, `go test ./...`.

Layout: `main.go` (flags), `server.go` (JSON API + embedded `web/`), `store.go` (one JSON file, atomic write, mode 0600), `internal/dossier/` (classifier, packs, stage gates, reminders, timeline, fees — pure logic with tests), `docs/` (Pages explainer).

Your data stays on your machine: no outbound network call, no telemetry, no connection to the FDA eServices portal, no document upload.

## Scope and accuracy

What it does **not** do, and the calls made where the rules could not be stated with confidence:

- **No FDA fees are shipped.** Every FDA amount starts at ₱0 and the estimate warns until you enter the current schedule. The surcharge defaults to the commonly applied Legal Research Fund rate of 1% with a ₱10 floor per payment, labelled *check current rules* and editable.
- **No processing times or validity periods are asserted.** Lead times (30 days to finish a pack; 60 days LTO review; 30/60/120 days CPR review by tier; follow-up after 30 quiet days; expiry reminders at 120/60/30 days) are this tool's planning conventions, all editable. LTO and CPR expiry dates are typed from the certificates.
- **The screening tier is not the FDA's category.** It decides which documents and lead time the plan assumes; the FDA assigns the official product category. Unmeasured pH or water activity is treated as the riskier case.
- **Pack items marked "check current rules"** are common practice, not a requirement we could cite to a section. The current requirement list on the FDA eServices portal always wins, and *notarize — confirm* means confirm whether the current form must be notarized.
- **Each variant is priced as its own CPR application**, which is common practice — check current rules.
- **Meat products:** whether the FDA or the National Meat Inspection Service registers a processed meat product is flagged for you to confirm, not decided.
- It does not file anything, store documents, cover drugs, cosmetics, devices or household hazardous substances, or handle import permits and LGU business permits beyond listing the business permit in the LTO pack.

Not legal advice. MIT licensed.
