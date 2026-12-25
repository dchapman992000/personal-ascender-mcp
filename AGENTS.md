# Personal ASCENDER MCP Connector

Build a private, read-only MCP connector for the account owner's children’s academic records. Read `PLAN.md` and `STATUS.md` before starting. Update `STATUS.md` when work or validation changes, and distinguish observed results from assumptions.

## Scope and conventions

- The current scope is Phase 1. Expose a single `get_grades` tool backed by deterministic, explicitly synthetic fixtures. Use Go, the official Go MCP SDK and stateless Streamable HTTP.
- Use Podman and kind locally. Run the OpenAI Secure MCP Tunnel client in the same Pod and forward to the Go server on loopback. Use the tunnel’s access controls for the synthetic POC. Exclude app-level OAuth, public ingress, Cloudflare Tunnel, DNS setup, persistent storage and GCP from Phase 1.
- Keep transport, tool logic, authentication and portal access separate as they are introduced. Prefer the Go standard library and small, concrete implementations. Keep MCP and authentication code independent of ASCENDER-specific concepts so they can be reused.
- Format Go code with `gofmt`, pin dependencies and deployment images, and verify discovery and invocation through the deployed MCP endpoint. Record the exact versions and redacted results in `STATUS.md`.

## Data and access

- Treat all student data as sensitive. Keep credentials, tokens, session cookies, student records and raw HAR captures out of Git, logs, screenshots and diagnostic exports. Disable request and response body logging. Commit only synthetic fixtures and use placeholders for secrets.
- Keep Phase 1 tunnel credentials in a restricted runtime key sourced from a local Kubernetes Secret and injected only into the sidecar. Keep administrative keys out of workloads. Restrict the tunnel association and plugin visibility to the intended contexts.
- Before connecting ASCENDER, confirm that the district or portal permits automated access and verify tunnel authorization and isolation, including denial outside the intended context. Never bypass CAPTCHA or MFA. Use a sanitized HAR when authorized and prefer a supported API, then a lightweight Go HTTP client if permitted.
- Keep academic tools narrowly scoped and read-only. Defer storage until historical tracking is requested.
