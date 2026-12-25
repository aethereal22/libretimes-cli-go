# Decisions

Records of choices in this repo that are hard to reverse: schemas, URLs, namespaces, the auth boundary, the shape of an API. One file per decision, `NNNN-title.md`, numbered in order. An accepted record is not edited except for its status line. A decision that changes gets a new record, and the old one is marked `superseded by NNNN`.

Not here: day-to-day choices (the issue's "Decided by the operator" comment holds those) and what the code does now. This repo is public: a record states a technical choice and its reasons only.

**Status.** `proposed` is context only. `accepted` is binding. `superseded by NNNN` is history. If a task conflicts with an accepted record, stop and open an issue labelled `open-question`; do not work around it.

**Flow.** The decision is first written into its issue as a "Decided by the operator" comment. If it is a one-way door, it is then promoted to a record here that links back to the issue, and the comment gets a link to the record. From then on the record holds the decision's text and the issue keeps the discussion. Link the record from the doc it affects. An agent may draft a record; the operator accepts it.

**Format** (about 30 lines at most):

```markdown
# NNNN. <The decision, as a short sentence>

**Status:** proposed | accepted | superseded by NNNN
**Issue:** #N. **Doc:** <the doc it affects>.

## Context
The problem and the constraints, in a few lines. Facts, not history.

## Decision
What we do, in the present tense.

## Rejected
- <Option>: why not.

## Consequences
What this makes easy, what it makes hard, what it rules out, and which rule or test enforces it.
```

## Index

| # | Decision | Status |
|---|---|---|
