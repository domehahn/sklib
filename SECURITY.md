# Security Policy

## Reporting Security Issues
Please report security concerns privately through GitHub Security Advisories.

## Scope
 provides canonical data models, serialization, and validators for the agent skill ecosystem.
Security boundaries:
- Rejection of malformed, oversized, or deeply recursive spec files
- Strict semantic validation of skill manifests and lockfiles
- Safe ref parsing preventing URL/namespace injection
