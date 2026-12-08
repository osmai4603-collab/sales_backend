# Execution & Evidence Protocol

## Execution record
For every meaningful step capture: step identifier, purpose, preconditions, responsible role, approval reference, start/end time, inputs and scope, action performed, output, status, validation result, evidence location, deviations and next decision.

## Execution discipline
- Use approved, versioned plans.
- Separate preparation, rehearsal and production execution.
- Prefer bounded, observable, restartable steps.
- Confirm target identity/environment before consequential action.
- Apply least privilege.
- Capture pre-change state and checkpoint evidence.
- Pause on unexpected results; do not improvise destructive fixes.
- Keep execution logs free of secrets and unnecessary personal data.

## Evidence integrity
Evidence must be attributable, time-bounded, relevant to a criterion and sufficiently complete to reproduce the decision. Distinguish direct evidence from assertion. Record missing evidence as a finding, not as a pass.

## Independent validation
The validator should not merely repeat the executor's success statement. Independently query or inspect the resulting state and compare it with the approved migration contract and acceptance criteria.
