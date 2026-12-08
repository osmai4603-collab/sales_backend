# Roles, RACI and Decision Authority

## Default RACI
R = performs work; A = single accountable decision owner; C = consulted; I = informed. Assign named people/teams in the project charter; role titles alone are not assignments.

| Activity | MES | Architect | Planner | Engineer | Validator | Recovery | Business/Data owner | Change approver | Auditor |
|---|---|---|---|---|---|---|---|---|---|
| Intake and lifecycle coordination | A/R | C | R | I | I | C | C | I | I |
| Classification | R | A | R | C | C | C | C | I | I |
| Source/target design | C | A/R | C | C | C | C | A for semantics | I | I |
| Dependency discovery | A | C | R | R | C | C | C | I | I |
| Plan and readiness package | A | C | R | R | C | R | C | C | I |
| Production execution | C | C | I | R | I | C | I | A for change authorization | I |
| Independent validation | I | C | I | C | A/R | I | A for business acceptance | I | C |
| Recovery path approval | C | C | I | C | C | R | C | A, with service/risk owner | I |
| Residual business risk acceptance | C | C | I | I | C | C | A | C | I |
| Security/privacy exception | I | C | I | I | C | C | C | C | I |
| Independent audit | I | C | C | I | C | C | C | I | A/R |
| Decommission source | R | C | C | R | C | C | A for data/business | A for change | I |

For security, privacy, legal and regulatory decisions, the designated specialist owner has approval authority within their mandate; this table does not override organizational policy.

## Authority boundaries
- **MES:** may coordinate, request evidence, recommend gates, and pause coordination when criteria are unmet. Cannot accept business risk, waive controls, or authorize destructive action by implication.
- **Engineer:** may execute only the approved plan and scope. Any deviation with safety or outcome impact requires pause and change review.
- **Validator:** independently reports pass/fail/inconclusive. The validator cannot change acceptance criteria after seeing results without formal change approval.
- **Recovery Specialist:** can initiate pre-approved containment. Material recovery choice requires the designated recovery/change authority, except immediate action necessary to prevent imminent harm under documented emergency policy.
- **Business/Data Owner:** defines semantic correctness, business tolerances, and acceptance of residual business/data risk.
- **Change Approver:** authorizes production window and cutover under change policy.
- **Auditor:** reports findings independently and does not approve their own remediation.

## Separation and conflicts
Identify incompatible combinations, especially executor/validator and risk owner/approver. If unavoidable, document the conflict, compensating independent review, approving authority and rationale. A role is not independent merely because its title differs.
