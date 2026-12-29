# Changelog

Notable changes to this project are recorded here.

## Unreleased

- Match Python's IDNA input handling and enforce the shared hostname limit after normalization.
- Remove workspace-specific host status and align release-check documentation with CI.
- Remove dated local Go test, lint, build, and generation results from the development guide.
- Clarify that process-plugin integrations require an externally supplied host and that this SDK
  does not provide process supervision.
