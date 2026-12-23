# Development status

The eight branches are cumulative implementation increments. Each contains
actual source, test cases or executable tooling relevant to its milestone;
none is signed off as a production release.

v0.1.0: manifest, CLI, private gRPC, SQLite WAL, Quadlet and OpenResty generation.
v0.2.0: resource admission and encrypted export primitives.
v0.3.0: restricted sandbox invocation and fencing logic; no untrusted execution.
v0.4.0: logical database backup and isolated encrypted snapshot retrieval.
v0.5.0: deployment registry metrics and alert rule.
v0.6.0: explicit image signature and vulnerability preflight.
v0.7.0: prerequisite probe and user installation.
v0.8.0: initial smoke test, risk register and consolidated acceptance gates.

Use the per-version acceptance files for outstanding work. The first CI run
failed at checkout; no live host tests have been executed in the authoring
environment. Resolve M01 and rerun regression checks before qualifying later
milestones. main is unchanged.
