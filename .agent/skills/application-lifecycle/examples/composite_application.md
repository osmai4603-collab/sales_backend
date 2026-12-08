# Pattern: Composite Application

A composite application contains multiple components with different startup,
readiness, work-admission, or shutdown behavior.

## Model the dependency graph

List each component, its prerequisites, the resources it owns, and the work it
creates or processes. Avoid a single undifferentiated “start everything” step.

```text
Shared Resource A ── Component B ── Work Source B
Shared Resource C ── Component D ── Work Source D
                         │
                    Coordinator
```

The diagram is illustrative only. Build the real graph from ownership and
runtime dependencies.

## Startup policy

- Start prerequisite resources before dependents.
- Independent components may start concurrently only when safe.
- Aggregate startup failures and stop components that already started.
- Define whether the application requires all components to be ready or can
  expose a safe degraded capability set.
- Never publish broad application readiness when a required work path is not
  usable.

## Shutdown policy

- Close all external work sources first.
- Drain each component according to its own work unit.
- Stop dependents before releasing their prerequisites.
- Do not stop a shared resource until every dependent component has completed
  or reached its documented forced-stop path.
- Collect all stop and cleanup errors instead of returning only the first one.

## Concurrency policy

The coordinator must own global termination. Component-local stop methods may
be independently idempotent, but they must not each initiate an uncoordinated
process-wide shutdown.

## Failure isolation and shared lifecycle

Define which component failures are capability-local and which are fatal to
the composite application. Specify the safe degraded capability set, shared
resource ownership, and recovery gates. Do not allow one component to release
a shared resource while another active component still depends on it.
