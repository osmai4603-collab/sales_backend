# Pattern: Request-Serving Application

This pattern applies to an application that receives discrete external
requests, commands, or sessions. It does not prescribe a transport or server
framework.

## Preparation

- Validate configuration and required security material.
- Construct request handlers and their dependencies.
- Register cleanup for each acquired resource immediately.
- Configure request admission, concurrency limits, and per-operation bounds
  using the project's established mechanisms.
- Keep readiness and admission closed.

## Startup

- Start prerequisite components before the component that accepts requests.
- Establish that the listener, dispatcher, or equivalent admission mechanism
  is actually active.
- Wait for all mandatory internal startup gates.
- Open admission and publish readiness as one coordinated transition.

Do not infer successful startup solely because a background start task was
scheduled. A failed admission component must prevent readiness.

## Operation

- Track accepted work sufficiently to know when draining is complete.
- Ensure individual operations have bounded behavior where the business
  contract requires it.
- Distinguish temporary dependency degradation from process inability to make
  progress.
- Prevent optional dependencies from unintentionally blocking unrelated
  capabilities.

## Drain and stop

1. Withdraw readiness or the equivalent availability declaration.
2. Close the local admission gate immediately.
3. Ask any external routing mechanism to stop sending new work, using the
   project's actual integration contract.
4. Wait for accepted work within the drain budget.
5. Apply an explicit policy to unfinished work at the deadline.
6. Stop request-producing components before shared resources they depend on.
7. Release resources and aggregate cleanup errors.

## Important edge cases

- A request is accepted at the same moment drain begins.
- A request starts a background task that outlives the request.
- A long-lived session does not follow the ordinary request completion path.
- A fatal dependency failure occurs while requests are active.
- Readiness is withdrawn externally but local admission remains open.

Each edge case needs an explicit contract and a targeted test.

## Recovery and observability

For each required capability, define whether dependency failure should close
all admission, restrict selected routes/work types, or trigger controlled
termination. Verify that readiness and local admission remain consistent and
that drain duration, in-flight work, and unfinished work are observable.
