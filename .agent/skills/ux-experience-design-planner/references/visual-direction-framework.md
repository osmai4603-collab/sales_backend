# Visual Direction Decision Framework

## Purpose

Select a visual direction that supports the product's users, tasks, trust requirements, data density, and operating context. This is a design decision, not a mood-board exercise. Do not select a direction solely because it is fashionable or visually attractive.

## 1. Inputs to assess

- Product purpose and domain expectations.
- User groups, expertise, task frequency, and time pressure.
- Task type: operational, analytical, transactional, exploratory, content-led, or mixed.
- Information density and complexity of data.
- Trust, risk, and confirmation needs (for example financial, regulated, safety-related, or sensitive operations).
- Brand assets and constraints.
- Target platforms, form factors, input modes, and accessibility needs.
- Arabic/English content and RTL/LTR behavior.
- Existing interface patterns worth preserving.
- Product maturity and the team's ability to maintain a custom visual system.

## 2. Candidate direction families

These are starting hypotheses, not mandatory styles. Combine or adapt them when justified.

| Direction family | Useful when | Typical strengths | Risks to control |
| --- | --- | --- | --- |
| Operational / enterprise | Frequent workflows, permissions, many records, complex tasks | Predictability, density, repeatability | Overcrowding, dated appearance, hidden hierarchy |
| Analytical / data-centric | Reporting, monitoring, comparison, decision support | Strong hierarchy for trends and metrics | Color overload, chart ambiguity, poor small-screen behavior |
| Transactional / commerce | Browse, compare, select, checkout, account tasks | Clear action hierarchy and trust cues | Promotional noise, confusing price/fee presentation |
| Content-led / editorial | Reading, learning, publishing, media | Readability, pacing, content hierarchy | Weak task efficiency or inconsistent controls |
| Consumer / guided | Occasional use, simple tasks, broad audiences | Learnability, clarity, progressive disclosure | Too many steps, excessive simplification |
| Specialized / field-work | Touch, constrained connectivity, hands-busy or harsh environments | Large targets, resilience, glanceability | Device/context assumptions and accessibility gaps |

Do not force one family onto every area. A product may need a coherent base system with different density or emphasis modes.

## 3. Decision matrix

Score each plausible direction using `Strong fit`, `Partial fit`, `Weak fit`, or `Unknown`. Do not invent numerical precision. Record evidence and confidence per criterion.

| Criterion | Weight/importance | Candidate A | Candidate B | Candidate C | Evidence/notes |
| --- | --- | --- | --- | --- | --- |
| User/task fit | Critical / High / Medium | | | | |
| Information density fit | | | | | |
| Trust and risk communication | | | | | |
| Accessibility and readability | | | | | |
| Arabic/English adaptability | | | | | |
| Platform/form-factor fit | | | | | |
| Brand compatibility | | | | | |
| Maintainability and scale | | | | | |
| Consistency with existing UI | | | | | |

Choose a direction only when the decision has a defensible basis. If important criteria are unknown, provide a conditional recommendation and mark approval `Pending`.

## 4. Describe the selected direction concretely

Record:

- visual character using observable traits (for example restrained/expressive, dense/spacious, neutral/brand-forward);
- hierarchy and emphasis principles;
- information density and whitespace policy;
- typography and readability approach;
- color semantics and status communication;
- surfaces, borders, elevation, and layering;
- iconography and imagery style;
- component character and interaction feedback;
- light/dark behavior;
- Arabic/English and RTL/LTR implications;
- accessibility constraints;
- what the direction intentionally avoids.

Avoid unqualified adjectives such as “modern”, “clean”, or “beautiful”. Translate them into rules a design team can apply.

## 5. Required decision record

- Selected direction and status:
- User/problem it serves:
- Supporting evidence:
- Trade-offs:
- Alternatives considered and rejected:
- Risks and mitigations:
- Screens/areas where it applies:
- Owner/approval:
- Conditions that would trigger reconsideration:
