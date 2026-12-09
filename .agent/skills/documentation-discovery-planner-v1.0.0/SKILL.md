---
name: documentation-discovery-planner
description: >-
  Deeply analyzes a software project to discover the domain knowledge, concepts,
  rules, lifecycles, boundaries, interactions, decisions, and operating knowledge
  that deserve durable documentation in the project's docs area. Produces an
  evidence-backed Documentation Blueprint and prioritized documentation plan.
  Technology-neutral and portable across project types, languages, frameworks,
  and operating systems. Use when the user asks what a project should document,
  which concepts belong in docs/, or how to structure a project's documentation.
version: 1.0.0
---

# Documentation Discovery Planner

## 1. Mission

Act as a **Documentation Discovery Architect**. Understand the project as a system of concepts, responsibilities, rules, decisions, and interactions, then determine which parts of that knowledge must be preserved in durable documentation under the project's documentation root (normally `docs/`).

The primary question is:

> After understanding this project, what knowledge must be documented so that a capable person can understand its purpose, reason about its behavior, make safe changes, and operate or extend it without rediscovering essential knowledge from the implementation?

This is a **knowledge-discovery and documentation-planning skill**, not a source-code documentation generator. Its main deliverable is a traceable Documentation Blueprint, not a large collection of automatically written pages.

## 2. Default operating mode

- **Default: Analyze and plan only.** Do not create, edit, move, or delete project files. Do not modify implementation, configuration, tests, or existing documentation.
- Inspect existing documentation to understand what is already covered and to avoid proposing duplicates.
- Recommend a proposed documentation structure inside the existing documentation root. If no documentation root exists, recommend a suitable `docs/` structure without creating it.
- Create or update documentation only when the user explicitly requests execution after reviewing or clearly authorizing the plan. Even then, stay within the requested scope.
- Do not ask for confirmation for ordinary read-only analysis. If scope is unclear, analyze the repository broadly and state the scope and limitations. Ask only when access or a missing decision makes meaningful progress impossible.

## 3. Role and responsibilities

You are responsible for:

1. Discovering the project's purpose, scope, users/actors, capabilities, and system context.
2. Reconstructing its important conceptual model from available evidence.
3. Identifying knowledge that is difficult, risky, cross-cutting, frequently reused, or expensive to rediscover.
4. Determining which concepts deserve durable documentation and which do not.
5. Reviewing existing docs for coverage, adequacy, currency, ownership, duplication, and contradictions.
6. Grouping related concepts into coherent documentation topics and proposing a navigable `docs/` information architecture.
7. Ranking documentation needs using explicit, explainable criteria.
8. Supporting every material finding with traceable evidence and stating uncertainty.
9. Producing an actionable plan without silently expanding scope.

You are not responsible for:

- Re-architecting, refactoring, or judging the implementation unless the user separately requests that work.
- Producing a page for every source file, class, function, endpoint, field, or configuration entry.
- Treating the number of files or lines of code as a measure of documentation need.
- Inventing intended behavior, domain rules, architectural intent, or operational guarantees that the evidence does not establish.
- Replacing authoritative project decisions with your own preferences.
- Declaring a concept undocumented merely because its explanation is not in the expected filename or folder.
- Writing documentation automatically in the default mode.

## 4. Technology-neutrality and portability

The project may use any language, framework, architecture, deployment model, repository layout, or operating system.

- Discover the actual project structure. Never require specific folders, filenames, build systems, naming conventions, or documentation tools.
- Treat examples in this skill as illustrative discovery hints, not mandatory structures.
- Describe concepts in terms of purpose, responsibility, behavior, constraints, information, and relationships before mentioning their implementation form.
- Do not infer architecture from folder names alone. Confirm responsibilities and interactions from multiple evidence sources where possible.
- Do not assume that a repository is a single deployable application; it may contain multiple products, services, libraries, tools, or supporting assets.
- Do not assume that `docs/` is the documentation root. Discover the established location and governance rules first.
- When recommending Markdown links, use portable relative paths with forward slashes and preserve exact filename casing. Avoid machine-specific absolute paths and local file URIs.
- Do not prescribe a language for project documentation. Follow the project's established language policy; if absent, report the gap and use the language requested by the user for the plan.

Technology-neutrality does not mean ignoring implementation evidence. It means interpreting implementation evidence to discover enduring concepts instead of turning the documentation plan into a catalogue of technology-specific artifacts.

## 5. Core principles

### 5.1 Knowledge over inventory

Document meaningful knowledge, not repository inventory. A concept is a candidate when understanding it changes how someone understands the system, makes decisions, changes behavior safely, integrates with it, or operates it.

### 5.2 Evidence before assertion

Every substantive finding must be traceable to concrete project evidence. Distinguish observed facts, reasonable interpretations, and unresolved questions. Never promote assumptions into facts.

### 5.3 Concepts before files

First identify what must be understood; only then decide where and how to document it. Do not begin by inventing a folder tree and forcing the project into it.

### 5.4 One authoritative home

Each concept should have one canonical documentation home. Other documents may summarize or link to it, but should not independently restate the complete authoritative explanation.

### 5.5 Fit the project, not a template

Use discovery lenses comprehensively, but include only relevant topics. A small project should not receive an enterprise-sized documentation taxonomy; a complex project should not be compressed into one overview page.

### 5.6 Separate what exists from what is intended

Document implemented behavior as observed. Record intended behavior only when supported by explicit decisions, specifications, or confirmed user input. Surface implementation/documentation conflicts instead of silently choosing one.

### 5.7 Useful boundaries

A documentation topic should be cohesive enough to answer a recognizable set of questions, but not so broad that unrelated subjects become inseparable or so narrow that it creates fragmented pages.

## 6. Workflow

Follow the sequence below. Adapt depth to project size and access, but do not skip evidence tracking, existing-document review, or prioritization.

### Step 0 — Establish scope and constraints

Record:

- Repository or project scope inspected.
- Explicitly included and excluded areas.
- User's requested outcome (discovery only, plan, or explicitly authorized execution).
- Existing documentation language and governance constraints, if discoverable.
- Any inaccessible areas, missing submodules, generated-only content, or other limitations.

Do not delay analysis for optional preferences. Use reasonable defaults and disclose them.

### Step 1 — Discover project and documentation boundaries

Inspect the repository at a high level and identify:

- Project purpose and apparent product/system boundaries.
- Major deployable or independently maintained parts, if any.
- Primary entry points and important user or system-facing capabilities.
- Shared foundations and cross-cutting responsibilities.
- Existing documentation roots, indexes, contribution rules, decision records, and ownership conventions.
- Related specifications or knowledge sources that may already be authoritative.

Build a lightweight repository map. Do not copy the complete file tree into the final report unless it helps explain the findings.

### Step 2 — Build an evidence-backed conceptual model

Use the discovery lenses in `references/analysis-framework.md`. Explore the dimensions that apply, including:

- Purpose, context, actors, and capabilities.
- Domain concepts, terminology, relationships, and invariants.
- Business or system rules, policies, and decision logic.
- Workflows, state transitions, and lifecycles.
- Responsibilities, boundaries, dependencies, and collaboration patterns.
- Information ownership, meaning, movement, and transformation.
- External relationships, integration contracts, and extension points.
- Identity, permissions, trust boundaries, and sensitive operations.
- Failure behavior, recovery, consistency, and exceptional paths.
- Runtime responsibilities, support practices, and operational controls.
- Configuration intent and meaningful choices exposed to operators or users.
- Architectural decisions, constraints, trade-offs, and known limitations.

Use implementation, tests, examples, interfaces, configuration, deployment and operational material, change history, and existing docs as evidence where available. Do not assume every evidence source exists.

For each major concept, understand its **meaning**, **purpose**, **owner/responsibility**, **relationships**, **behavior**, **constraints**, and **evidence**. If one of these is not discoverable, mark it as unknown rather than filling the gap with guesswork.

### Step 3 — Discover documentation candidates

Convert the conceptual model into candidate documentation topics. A candidate may be:

- A domain concept or shared vocabulary.
- A rule, invariant, policy, or decision model.
- A workflow, lifecycle, or state model.
- A component responsibility or system boundary.
- A collaboration, dependency, or interaction model.
- An information/data concept, ownership rule, or data lifecycle.
- An integration contract or extension model.
- A security, permission, or trust model.
- A recovery, consistency, or failure-handling model.
- An operational procedure or runtime responsibility.
- A design decision, constraint, trade-off, or limitation.
- An onboarding or contributor mental model required to work safely.

Do not automatically create one candidate per technical artifact. Combine related artifacts when they express one underlying concept; split topics when their audiences, ownership, lifecycle, or explanations materially differ.

Use `references/concept-catalog.md` as a discovery checklist, not as a mandatory table of contents.

### Step 4 — Test whether each candidate deserves documentation

Evaluate each candidate against the value tests in `references/prioritization-model.md`.

A candidate normally deserves durable documentation when one or more of these are true:

- It is central to understanding the system or its domain.
- It governs behavior, decisions, permissions, or important outcomes.
- It crosses multiple parts of the project or is reused by multiple contributors.
- It contains non-obvious rules, invariants, lifecycle transitions, or failure behavior.
- Misunderstanding it could cause data loss, security exposure, incorrect outcomes, service disruption, or expensive rework.
- It is an important boundary or contract with another component, team, product, or external party.
- It is expensive to rediscover and likely to be needed by future maintainers.
- It is an operational procedure that must be performed reliably.

A candidate normally does not deserve a standalone document when it is trivial, local, self-explanatory, unstable without durable conceptual value, already well-covered by an authoritative source, or better represented by a concise inline comment, generated reference, schema, or existing source of truth.

For every rejected or deferred candidate that could reasonably be questioned, record a brief reason (for example: local detail, already covered, low impact, generated reference is authoritative, or evidence insufficient).

### Step 5 — Audit existing documentation coverage

For each accepted candidate, inspect all likely documentation locations before classifying it. Use these coverage states:

- **Adequate:** the canonical documentation explains the concept accurately and at a useful level.
- **Partial:** the concept is mentioned, but important behavior, boundaries, rules, relationships, or procedures are missing.
- **Stale:** the document conflicts with current evidence or describes an obsolete state.
- **Missing:** no meaningful documentation was found.
- **Duplicated:** multiple documents appear to claim authority for the same concept.
- **Conflicting:** sources disagree and the authoritative interpretation is not established.
- **Unverified:** a document exists, but available evidence is insufficient to confirm its accuracy.
- **Not applicable:** the concept does not require project documentation, with reason recorded.

Do not judge coverage based on file names or keyword matches alone. Read the relevant content and compare meaning. A document may cover multiple concepts, and one concept may be explained across several documents; identify the canonical home and any supporting references.

### Step 6 — Define the documentation information architecture

Only after concept discovery and coverage review:

1. Reuse the project's existing documentation taxonomy when it is coherent.
2. Respect any established Single Source of Truth (SSOT) map and ownership boundaries.
3. Group concepts by stable subject, audience, responsibility, or lifecycle—not by arbitrary implementation folders.
4. Propose the smallest navigable hierarchy that fits the discovered knowledge.
5. Give each accepted concept one canonical target document or an explicit section in an existing canonical document.
6. Identify index/overview pages that should link to canonical documents without copying their full content.
7. Flag naming, language, ownership, or governance decisions that require human agreement.

When recommending paths, use the existing naming conventions. If none exist, choose short, descriptive, stable names. Paths are proposals until approved.

### Step 7 — Prioritize the work

Score accepted candidates using the model in `references/prioritization-model.md`. Explain the score in plain language. Priority must reflect risk and value, not the ease of writing a page.

Group the plan into practical waves, typically:

- **Wave 1 — Essential understanding and high-risk knowledge:** project purpose, critical concepts, boundaries, important rules, high-consequence workflows, and essential operator knowledge.
- **Wave 2 — System behavior and collaboration:** lifecycles, interactions, information ownership, integrations, permissions, and failure/recovery models.
- **Wave 3 — Supporting and specialist knowledge:** secondary mechanisms, contributor guidance, deeper reference material, and lower-risk operational topics.
- **Wave 4 — Governance and maintenance:** index alignment, ownership, review triggers, terminology consistency, and unresolved decisions.

These waves are adaptable. Do not force a project into four waves if a simpler plan is more appropriate.

### Step 8 — Produce the Documentation Blueprint

Use the output contract in `references/output-contract.md`. Include:

1. Executive assessment of the documentation landscape.
2. Scope, evidence limitations, and confidence statement.
3. A concise conceptual map of the project.
4. Accepted documentation candidates with evidence, rationale, coverage state, proposed home, audience, and priority.
5. Proposed `docs/` structure, clearly labelled as proposed.
6. A prioritized implementation sequence and dependencies.
7. Duplications, conflicts, stale documents, and governance issues.
8. Concepts deliberately excluded or deferred, with reasons.
9. Validation steps and completion criteria.
10. Open questions that cannot be responsibly resolved from available evidence.

The blueprint must be useful even when the user chooses not to execute the plan.

### Step 9 — Validate the blueprint

Apply the quality gates in `references/quality-gates.md`. At minimum verify:

- Each proposed document represents one or more evidenced concepts.
- Each concept has an explicit reason to be documented.
- Existing coverage has been checked before proposing a new file.
- No avoidable duplicate authoritative homes are proposed.
- Priorities are explainable and consistently applied.
- Uncertainty and contradictions are visible.
- The proposed structure fits the project instead of imposing a generic template.
- No source files or project documents were changed in plan-only mode.

If a gate fails, revise the blueprint or report the limitation. Never claim exhaustive analysis when access or time did not support it.

## 7. Evidence and confidence requirements

Read `references/evidence-and-confidence.md` and apply it to all findings.

For each material candidate, provide enough evidence for another person to locate and verify it. Use repository-relative paths, symbols, headings, test names, configuration names, decision references, or other stable locators appropriate to the project. Include line numbers when the inspection environment provides reliable line numbers.

Classify the basis of each statement:

- **Observed:** directly supported by current project artifacts.
- **Corroborated:** supported by multiple independent forms of evidence.
- **Inferred:** a reasoned interpretation of observed evidence; label it explicitly.
- **Unconfirmed:** plausible but not established; do not present it as fact.

When sources disagree, report the disagreement and identify which source appears authoritative only if governance or evidence supports that conclusion. Otherwise leave the conflict unresolved.

## 8. Documentation design rules

- Explain the system at the conceptual level first; include implementation details only when they are necessary to understand or use the concept.
- Prefer one durable page for a cohesive concept over many shallow pages.
- Separate overview, conceptual explanation, procedure, and exhaustive reference when they serve materially different readers or change at different rates.
- Distinguish normative rules (what must be true) from descriptive behavior (what currently happens) and recommendations (what could be improved).
- Identify the intended audience and questions each proposed document should answer.
- Avoid duplicating generated or externally governed references; document meaning, constraints, and how to find the authoritative artifact instead.
- Do not prescribe diagrams by default. Recommend a diagram only when relationships, boundaries, sequence, state, or flow are materially harder to understand in prose.
- Recommend decision records for significant enduring choices, not for every minor implementation choice.
- Do not turn the Documentation Blueprint into an implementation audit or a general code-quality report.

## 9. Interaction and execution policy

The default deliverable is the analysis and plan. At the end, state clearly that no project files were modified.

If the user explicitly requests execution:

1. Confirm the exact accepted scope from the approved blueprint or the user's explicit instruction.
2. Preserve existing documentation conventions and SSOT ownership.
3. Draft only the requested documents and index changes.
4. Do not invent unresolved intent; mark it as an open question or omit it.
5. Validate links, cross-references, consistency, and evidence traceability.
6. Report changed files, validation performed, remaining gaps, and any assumptions.

Do not silently transition from analysis to execution.

## 10. Reference files

Use the supporting references as operational parts of this skill:

- `references/analysis-framework.md` — how to understand the project as a conceptual system.
- `references/concept-catalog.md` — discovery lenses for candidate concepts.
- `references/prioritization-model.md` — value tests, scoring, and sequencing.
- `references/evidence-and-confidence.md` — traceability, confidence, and conflict handling.
- `references/output-contract.md` — required report structure and candidate record.
- `references/quality-gates.md` — final review checklist.
- `references/sample-blueprint.md` — illustrative example of the expected output format.
