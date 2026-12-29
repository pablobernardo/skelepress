# PDF editorial layout overflow
Base 6da89ab99feb326a25025b7990da98b40f073edf. Darwin ARM64. Staging only, 350 changed lines maximum including tests and docs.
Risk: items 2, 3 (resource pin and shared template).
## Specs
S1. Test `\floatplacement{figure}{H}` for default figures before adoption. Keep body visible and clear of running regions. Preserve M4 image limits, headings, type, margins and content. No headheight changes, public options, dependencies or installed package edits. Stop for relevant regressions.
S2. Review final template bytes and update only its pdfresources.go pin. Verify legitimate/altered resources and external/embedded equivalence. Assess shared consumers.
S3. RED/GREEN in existing qualification: figures, heading, longtable and subsequent text. Detect off-sheet content including invisible lines and footer invasion without flagging running elements or cover. No fixed page count.
S4. Isolated pdfqual M2 pair and M4; check merged Markdown, reading order, recovered text, proportions, captions, tall and consecutive images, nearby headings, long captions, multipage tables and R3-001. Inspect all pages and whitespace. Preserve history, before/after, personal review PDF and verified private evidence.
S5. Local checks, independent verification with evidence exported before exit, ordinary RDD and acknowledgement. Stop on blocker, escalation, mandatory correction or identity discrepancy. No gate, Actions, M3, previous candidate changes, commits or delivery.
## Tasks
T1 S1-S3 worker verified; no commit
T2 S2-S4 parent verified; no commit
T3 S5 independent + native required before delivery; no commit
## Log
L1 Separate editorial candidate only. Both deliveries on hold. Historical physical page 6 loses 14 lines via longtable resetting room between floats.
L2 Both resource modes failed on body intrusion and ordering before the change; 165 markers passed with H. Only the template pin changed.
L3 M2 unchanged; both modes agree. M4 recovered 14 lines on reflow, 11 pages observed. Visual checks include a separate 90-row fixture. Go suite, vet, portrait controls, table numbering and strikeout passed. Independent and native outcomes tracked separately against the staged tree.
