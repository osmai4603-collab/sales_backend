# Migration Classification and Assurance Tiers

Classify both the migration **type** and its **impact tier**. A migration may involve multiple types; apply all relevant methodology references. Classification is a decision aid, not a substitute for judgment.

## Type classification
- Data/state; schema/structure; application/behavior; infrastructure/environment; API/interface/contract; platform/provider; configuration/policy; identity/security boundary; operational/process; or mixed.
- Record source, target, what changes, what remains invariant, affected consumers, and whether the migration includes redesign/refactoring.

## Impact dimensions
Assess: business/service criticality; sensitivity and volume of information; number and criticality of consumers; downtime and data-loss tolerance; reversibility; blast radius; external/regulatory obligations; dependency uncertainty; and recovery complexity. Record evidence and unknowns for each.

## Assurance tiers
| Tier | Indicative profile | Minimum assurance |
|---|---|---|
| T1 — Limited | Reversible, isolated, low-impact, no sensitive/critical state | Named owner, scope, basic risk review, execution record, outcome check |
| T2 — Material | Several consumers or meaningful operational/data impact; recovery feasible | Full charter/plan, dependency map, risk register, rehearsal where feasible, readiness gate, independent validation |
| T3 — High | Critical workflow/data, material downtime or loss exposure, complex dependencies, difficult recovery | T2 plus independent gate review, tested recovery, detailed cutover plan, quantified thresholds, formal risk acceptance, enhanced monitoring |
| T4 — Critical | Enterprise/regulated/safety-critical impact, broad blast radius, irreversible or uncertain recovery | T3 plus executive/service-owner sponsorship, independent assurance, scenario rehearsal, explicit contingency authority, formal change approval and post-cutover assurance |

## Classification rules
1. Choose the highest tier supported by credible impact, not the easiest tier to execute.
2. If key facts are unknown, classify provisionally at the higher plausible tier until discovery resolves them.
3. Reassess after discovery, design changes, new dependencies, incidents or scope changes.
4. Record classifier, date, rationale, evidence, approver and any exception.
5. Do not reduce tier solely to meet a deadline or avoid controls.
6. Tier determines assurance depth, not whether core controls apply. Authorization, sensitive-data protection, evidence, acceptance criteria and safe recovery remain mandatory.

## Classification record
- Migration ID/type(s):
- Source → target:
- Impact dimensions and evidence:
- Initial/provisional tier:
- Unknowns that may change tier:
- Final tier and rationale:
- Classified by / reviewed by / date:
