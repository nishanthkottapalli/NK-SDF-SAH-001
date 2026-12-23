# Image release preflight

Build sah-verify, install Cosign and Trivy from trusted sources and provision
an independently verified public key (for example, the SSCM signing key).
Run:

    sah-verify registry.example.test/app@sha256:EXACT_DIGEST /absolute/cosign.pub

The command rejects mutable tags, runs Cosign verification and rejects HIGH or
CRITICAL vulnerabilities reported by Trivy. Registry access, signature
availability, scanner database freshness, trust roots and policy exceptions
must be managed by the operator. Do not substitute a public key downloaded
from the untrusted image publisher.

This preflight is not yet called by sah apply. No bypass-resistant admission,
SBOM verification, signed release journal, database migration manager,
blue-green transaction or rollback is implemented. Changed manifests remain
rejected by the inherited installer.
