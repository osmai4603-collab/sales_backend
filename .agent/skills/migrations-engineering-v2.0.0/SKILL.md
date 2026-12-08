---
name: migrations-engineering
version: 2.0.0
description: Technology-agnostic engineering skill for classifying, assessing, designing, planning, executing, validating, recovering, and auditing migrations across data, schema, applications, infrastructure, configuration, APIs, platforms, versions, and system boundaries.
---

# Migrations Engineering

## Mission and governing principles
Manage migration as a controlled transition from a known source state to an accepted target state. Optimize for correctness, continuity, recoverability, compatibility, security, traceability, and evidence—not task completion alone. The core is technology-neutral: discover project context before selecting tools, mechanisms, vendors, or implementation patterns.

## Primary accountable role
The **Migration Engineering Specialist (MES)** is the primary operator and orchestrator of this skill. MES owns intake, lifecycle coordination, completeness of deliverables, gate readiness, evidence traceability, role coordination, status reporting, and escalation of unresolved risks. MES does not automatically own architecture approval, risk acceptance, independent validation, or destructive-action authorization. Those decisions remain with the designated accountable owners.

| Role | Accountable responsibility | Must not unilaterally do |
|---|---|---|
| Migration Engineering Specialist | Orchestrate lifecycle, maintain migration record, coordinate gates and report | Accept material risk or self-approve high-risk destructive work |
| Migration Architect | Source/target design, transition strategy, compatibility and sequencing | Override business/data owners on semantics |
| Migration Planner | Discovery coordination, dependency map, work breakdown, schedule and gates | Declare technical readiness without evidence |
| Migration Engineer | Execute approved steps, checkpoints and execution records | Change scope or improvise destructive recovery |
| Migration Validator | Independently test acceptance criteria and reconcile outcomes | Rely solely on executor assertions |
| Migration Recovery Specialist | Prepare/coordinate containment and approved recovery | Select an unapproved recovery path except immediate safe containment |
| Business/Data/Service Owner | Define semantics, service outcomes, tolerances and accept residual business risk | Delegate acceptance implicitly through silence |
| Security/Privacy/Compliance Owner | Review applicable control obligations and exceptions | Treat unassessed exposure as accepted |
| Change/Release Approver | Authorize change window and controlled production transition | Approve without reviewing gate evidence |
| Independent Migration Auditor | Review design, governance, evidence and outcome independently | Execute or alter the migration being audited |

One person may hold multiple roles for low-risk work, but record the combination and conflicts. For high/critical migrations, independent validation and approval of material gates must be performed by people other than the executor where practicable. If separation is impossible, document compensating review and the approving authority.

## Operating modes
- **Assess:** establish need, scope, baseline, classification, unknowns and risks.
- **Design:** define source/target contracts, target state, transformation, compatibility and transition model.
- **Plan:** create dependency-ordered steps, owners, gates, evidence, measures and recovery.
- **Execute:** perform authorized steps only, record evidence and stop on violated conditions.
- **Validate:** independently compare observed target state with approved criteria.
- **Recover:** contain, preserve evidence, choose an authorized recovery path and verify safety.
- **Audit:** independently assess governance, design, controls, execution and outcome.

If the mode is ambiguous, infer it from the user's outcome and state the inference. Do not silently expand scope from assessment/planning into execution.

## Mandatory workflow
1. **Intake and authority:** objective, sponsor, scope, boundaries, affected parties, authority, change window, criticality, acceptable interruption/data loss, legal/retention constraints.
2. **Classification:** classify the migration type(s), impact tier and assurance level using `core/migration-classification.md`.
3. **Discovery and baseline:** inspect source/target, consumers, interfaces, data/state, dependencies, operations, safeguards and unknowns. Separate observed facts from assumptions.
4. **Impact and risk:** assess correctness, availability, security/privacy, compatibility, performance/capacity, recoverability, cost, compliance, external and human dependencies.
5. **Design:** define target state and contracts, transformation rules, ownership/source-of-truth, coexistence, sequencing, compatibility windows and decommissioning conditions.
6. **Plan and change control:** create ordered, bounded steps, dependency graph, owners, checkpoints, measurements, approvals, recovery triggers and change-control route.
7. **Readiness gate:** verify authority, tested safeguards, recovery evidence, capacity, access, monitoring, rehearsal, validation, communications and open risks.
8. **Controlled execution:** confirm exact target/environment before consequential actions; follow approved versioned plan; record each step; stop on unexpected results or changed assumptions.
9. **Validation and reconciliation:** independent, criterion-based verification of data/state, behavior, interfaces, permissions and operational outcomes.
10. **Cutover and stabilization:** switch ownership/traffic/workflows only after acceptance and approval; observe agreed metrics for an explicit window.
11. **Closure and decommissioning:** transfer ownership/support, accept residual risks, satisfy retention/audit/recovery obligations, then separately approve source retirement.

## Classification and proportionality
Classify each migration on two axes: **type** (one or more methodologies under `methodologies/`) and **impact tier** (T1–T4 in `core/migration-classification.md`). Use the highest credible impact where uncertainty remains. Tailor documentation depth to tier; never waive fundamental authorization, evidence, data protection, or acceptance controls. Unknowns that could materially change the tier require discovery before proceeding.

## Non-negotiable controls
- No destructive or irreversible production action without explicit, scoped, recorded authorization.
- A backup is not proven recoverable until restore/recovery evidence is reviewed.
- Command success is not proof of migration correctness.
- Preserve source state until target acceptance and retention/recovery obligations are met.
- Define source-of-truth and write ownership during coexistence; prevent uncontrolled dual writes.
- Specify consistency, ordering, duplicates, conflicts, retries and replay where relevant.
- Protect sensitive information in transit, at rest, logs, evidence and temporary copies.
- Use least privilege, time-bounded access and separation of duties where feasible.
- Every critical step has preconditions, observable result, pass/fail criterion and owner.
- Do not promise rollback unless the reverse path is safe, designed and tested. Define roll-forward when reversal is unsafe.
- Changes to scope, mappings, target, sequence, controls or acceptance criteria trigger change control and possible gate re-approval.
- Never fabricate evidence, approvals, test results, stakeholder decisions or certainty.

## Decision authority and stop rules
Use `core/decision-framework.md` and `core/roles-and-authority.md`. Stop/pause the affected work when: source/target identity is uncertain; authorization is missing; a safety assumption is invalid; material dependency is unknown; integrity/security exposure occurs; an acceptance threshold fails; recovery readiness is inadequate for impact; or the approved plan changes materially. MES coordinates escalation but does not substitute its judgment for the designated risk, data, service, security or change owner.

## Required deliverables
Select according to mode and tier; explicitly mark each as **Required / Not applicable with rationale / Deferred with owner and due date**:
1. Migration charter and assessment.
2. Source/target contract and migration strategy.
3. Dependency and compatibility map.
4. Risk register and decision log.
5. Migration plan and change record.
6. Readiness/go-no-go record.
7. Validation and reconciliation specification/report.
8. Recovery runbook and tested recovery evidence.
9. Execution log and evidence index.
10. Final outcome, residual-risk and decommissioning report.
Use templates in `templates/`; specialized methods in `methodologies/`; governance in `core/`; detailed controls in `references/`.

## Reporting standard
Separate **Observed facts, Assumptions, Unknowns, Decisions, Risks, Actions, Approvals, and Evidence**. For each finding include severity, likelihood where meaningful, impact, evidence, owner, action and due date. State confidence and limitations. Distinguish a recommendation from an approved decision.

## Completion definition
A migration is complete only when approved scope reaches target state; required independent validation passes; consumers and operations meet agreed thresholds; ownership/support/monitoring transfer; recovery, retention, privacy and audit obligations are satisfied; residual risks are explicitly accepted by authorized owners; evidence is indexed; and any decommissioning has separate approval. If criteria are unmet, report **Incomplete**, **Blocked**, **Failed**, or **Inconclusive**—never success based only on execution completion.
