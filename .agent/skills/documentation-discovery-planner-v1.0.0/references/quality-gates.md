# Documentation Blueprint Quality Gates

A blueprint is ready to deliver only when it passes the applicable gates below. Mark each as Pass, Partial, Fail, or Not applicable and explain partial/failing results.

## A. Scope and understanding

- [ ] Project boundaries and inspected scope are stated.
- [ ] The project purpose is supported by evidence or explicitly marked uncertain.
- [ ] Important actors, capabilities, concepts, workflows, and boundaries are represented where relevant.
- [ ] The analysis does not confuse repository organization with the conceptual model.
- [ ] Multiple project parts or products are not incorrectly collapsed into one system.

## B. Concept selection

- [ ] Candidates represent durable knowledge, not a file/function inventory.
- [ ] Each candidate answers a recognizable reader need.
- [ ] Each candidate has a reason to exist as documentation.
- [ ] Trivial, unstable, duplicated, or low-value topics are not promoted without justification.
- [ ] The candidate set covers relevant high-risk areas without forcing irrelevant catalog categories.

## C. Evidence and accuracy

- [ ] Every material candidate has useful repository-relative evidence.
- [ ] Evidence explains what it proves, not just where a file exists.
- [ ] Observed facts, inferences, and unknowns are distinguished.
- [ ] Evidence strength and confidence are not conflated with priority.
- [ ] Contradictions and unsupported intentions are called out.
- [ ] No unsupported guarantee, rule, owner, target, or policy is invented.

## D. Existing documentation and SSOT

- [ ] Existing documentation was reviewed before proposing new pages.
- [ ] Coverage states reflect content, not merely filenames or keyword presence.
- [ ] Existing authoritative sources are reused where appropriate.
- [ ] Duplicated or conflicting sources are identified.
- [ ] Each concept has one proposed canonical home or an explicit reason for sharing a location.
- [ ] The proposed plan respects known documentation governance.

## E. Structure and usability

- [ ] The proposed hierarchy is derived from discovered concepts.
- [ ] It is proportionate to the project's size and complexity.
- [ ] Document names are clear, stable, and consistent with existing conventions.
- [ ] Each proposed page has a concise purpose and defined scope.
- [ ] Links/index placement can make the proposed material discoverable.
- [ ] Relative links and path casing are portable where links are proposed.

## F. Prioritization and actionability

- [ ] Scores use the defined criteria consistently or deviations are explained.
- [ ] High-consequence knowledge is not buried under low-value reference work.
- [ ] Dependencies and sequencing are stated where material.
- [ ] Every work wave has practical acceptance criteria.
- [ ] Deferred topics have understandable reasons.

## G. Scope safety and reporting

- [ ] The skill did not modify project files in analysis-only mode.
- [ ] The report states its limitations and inspection depth honestly.
- [ ] It does not claim exhaustive coverage without adequate evidence.
- [ ] The user can approve, reject, or reprioritize individual recommendations.
- [ ] The final status clearly states whether any files were changed.

## Release decision

- **Ready:** no failures in evidence, scope safety, or candidate traceability; remaining partial items are disclosed.
- **Conditionally ready:** one or more non-critical gates are partial, with clear limitations and follow-up actions.
- **Not ready:** material findings lack evidence, the conceptual model is unreliable, or the report imposes an unsupported structure.
