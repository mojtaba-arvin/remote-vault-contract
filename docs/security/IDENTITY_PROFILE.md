# Production identity and tenant authorization profile

**Status:** normative proposal for production implementations; not implemented or validated by the in-memory mock. This profile supplements the high-level identity requirements in `spec/v1.md` and is a release gate under #18 and #12.

## 1. Security boundary

The API authenticates bearer access tokens issued by a configured trusted identity provider. Credential issuance, login, phone verification, OTP, refresh-token storage and account recovery remain outside the Remote Vault contract.

The mock credential `Bearer mock:<subject>` is exclusively for the loopback-only conformance server. A production deployment MUST reject it, including when it appears to contain a plausible subject.

All protected traffic MUST use TLS. Tokens MUST be redacted from application logs, reverse-proxy logs, traces, metrics labels and error responses.

## 2. Deployment profile

Each deployment MUST configure, as immutable deployment settings:

- Exact trusted `issuer` identifiers (case-sensitive string comparison).
- Exact expected API `audience` value(s); audience matching MUST NOT use substring or wildcard matching.
- Allowed signing algorithms and key types. The allow-list MUST be explicit, asymmetric and compatible with the issuer's published keys. `none`, algorithm/key-type confusion and algorithms not in the configured allow-list MUST be rejected.
- Trusted JWKS URI(s), TLS trust policy, cache lifetime and maximum stale-key grace period.
- Maximum accepted token age and clock-skew allowance.
- Required scopes for each protected operation.
- Revocation source and maximum revocation propagation delay.
- Subject mapping rule and, where applicable, the tenant-membership authorization source.

These values MUST NOT be accepted from request parameters, untrusted token headers, client-controlled discovery URLs or tenant data.

## 3. Token validation

For every protected request, validation MUST complete before resource lookup or mutation:

1. Parse the Authorization scheme and bearer token strictly. Reject missing, malformed, duplicated or ambiguous credentials.
2. Parse the signed token using a maintained JOSE implementation. Reject malformed encodings, duplicate JSON members, unsupported critical headers and tokens exceeding configured size limits.
3. Select a key only from the configured issuer's trusted JWKS set. The untrusted `kid` may select among already trusted keys; it MUST NOT select a URL, issuer or algorithm.
4. Verify the signature using the configured algorithm/key-type allow-list. Reject `none`, symmetric/asymmetric confusion, unknown keys and invalid signatures.
5. Require exact configured `iss` and `aud` matches. If multiple audiences are allowed, at least one exact configured audience must be present.
6. Require `sub`, `iat` and `exp`; require `nbf` when present. Validate numeric date types, expiry, not-before, issued-at plausibility, maximum token age and configured clock skew. Reject tokens with `exp <= iat`.
7. Require the configured access-token type/profile. If the issuer uses JWT access tokens, deployments SHOULD follow the JWT access-token profile and require `typ=at+jwt` where supported by the issuer. An ID token MUST NOT be accepted as an API access token.
8. Check revocation using the configured `jti`/token identifier or trusted introspection mechanism. If revocation cannot be checked within the deployment's declared freshness policy, fail closed for operations that require current revocation state.
9. Derive the authenticated subject exclusively from the verified `sub` claim after applying the configured issuer namespace. Do not accept subject or tenant overrides from the client.
10. Authorize the requested operation using the verified scope/permissions and current tenant membership.

The API MUST return the same non-enumerating unauthenticated response for invalid, expired, revoked, wrong-issuer, wrong-audience and bad-signature tokens. It MUST NOT reveal which validation step failed to an unauthenticated caller.

## 4. JWKS retrieval, caching and rotation

- JWKS endpoints MUST be configured/trusted per issuer and fetched over authenticated TLS.
- The API MUST bound response size, fetch timeout, redirect policy, cache lifetime and refresh frequency.
- Cache keys MUST include the issuer and key identifier; a `kid` collision across issuers MUST NOT share key material.
- A known cached key MAY be used only within the configured maximum staleness window and only while its issuer/key validity policy remains satisfied.
- An unknown `kid` MAY trigger a rate-limited refresh from the configured JWKS URI. If the key remains unknown, reject the token.
- A JWKS outage MUST NOT cause the API to trust a key supplied by the token or silently disable signature verification.
- Key rotation MUST support an overlap period in which old and new valid keys are published. Retired/revoked keys MUST stop validating tokens within a documented maximum propagation interval.
- Operators MUST be able to invalidate cached keys and revoke issuer trust during compromise response.

## 5. Claims and authorization semantics

| Claim / input | Required handling |
|---|---|
| `iss` | Exact match against configured issuer |
| `aud` | Exact match against configured API audience |
| `sub` | Required stable subject; sole source for the contract's authenticated principal |
| `exp` | Required; reject expired tokens |
| `iat` | Required; enforce plausible issue time and maximum age |
| `nbf` | Validate when present |
| `jti` | SHOULD be present; required when the deployment's revocation design uses per-token revocation |
| `scope` / permissions | Required operation permission; parse according to issuer profile, never substring-match |
| tenant/org claim | Not an authorization grant by itself; verify current membership and resource ownership server-side |
| `client_id` | Audit/context only; never a replacement for `sub` or tenant authorization |

A single-user deployment MAY map the verified subject directly to one account. A multi-tenant deployment MUST define a stable tenant-membership lookup and MUST authorize every resource against both the verified principal and the selected tenant membership. A client-supplied tenant ID is only a selector and MUST NOT grant membership.

The contract's resource ownership boundary is the authenticated subject. Implementations MUST return non-enumerating `404 NOT_FOUND` for another subject's resource, even when the caller has a valid token for a different account.

## 6. Revocation and session lifecycle

Deployments MUST document the revocation source and maximum time between revocation and enforcement. Revocation MUST be checked on every protected request or through a cache whose maximum staleness is within that documented bound.

Session revocation, device revocation and account deletion MUST invalidate the corresponding API authorization state before cleanup is reported as complete. If access tokens remain cryptographically valid after a local logout, the API MUST enforce the local revocation state independently.

For opaque tokens, a deployment MAY use trusted introspection instead of local JWT verification, provided the introspection endpoint is configured out-of-band, authenticated, bounded by timeouts and fail-closed, and returns issuer/audience/subject/scope/expiry/revocation-equivalent data with the same guarantees.

## 7. Required negative and positive vectors

Each production adapter MUST execute these vectors against the actual identity-enabled deployment, using a dedicated test issuer and synthetic users. The local mock's `mock:<subject>` tests are not substitutes.

| Vector | Input condition | Expected result |
|---|---|---|
| IDN-001 | Valid signature, configured issuer/audience, active subject, required scope | Request proceeds to resource authorization |
| IDN-002 | Missing or malformed bearer token | 401 `UNAUTHENTICATED` |
| IDN-003 | Expired token | 401 `UNAUTHENTICATED` |
| IDN-004 | Wrong issuer | 401 `UNAUTHENTICATED` |
| IDN-005 | Wrong audience | 401 `UNAUTHENTICATED` |
| IDN-006 | Invalid signature, `none`, disallowed algorithm or key-type confusion | 401 `UNAUTHENTICATED` |
| IDN-007 | Unknown `kid` after bounded trusted JWKS refresh | 401 `UNAUTHENTICATED` |
| IDN-008 | Revoked token or session | 401 `UNAUTHENTICATED` within the documented revocation bound |
| IDN-009 | Valid token missing required operation scope | 403 `FORBIDDEN`; no resource lookup/mutation |
| IDN-010 | Valid principal attempts another subject's resource | 404 `NOT_FOUND`; no existence disclosure |
| IDN-011 | Client supplies a different subject/tenant in body, query or header | Override ignored; authorization uses verified principal and membership |
| IDN-012 | JWKS endpoint unavailable and no acceptable cached key exists | Fail closed; no unverified fallback |
| IDN-013 | Signing key rotates from old to new key | Both accepted only during configured overlap; retired key rejected by deadline |
| IDN-014 | ID token presented where API access token is required | 401 `UNAUTHENTICATED` |

For each vector, record exact deployment configuration version, test issuer/key-set version, API commit, adapter commit and exact-head CI run. Never include production credentials or real user data in fixtures or artifacts.

## 8. Operational requirements

- Separate issuer trust configuration from application data and tenant configuration.
- Restrict JWKS egress to configured hosts; prevent SSRF through token-controlled URLs.
- Alert on repeated invalid signatures, unknown `kid`, revoked-token use and authorization denials without logging tokens.
- Maintain key-rotation, issuer-compromise and emergency-revocation runbooks.
- Test cache invalidation and rotation behavior in CI and scheduled deployment drills.
- Document the clock synchronization source and alert when drift exceeds the allowed skew.
- Keep token claims out of metric labels and avoid logging unnecessary personal data.

## 9. Acceptance boundary

This document defines the contract-side profile and test expectations. It does not provide a production identity adapter or prove that any deployment enforces these controls. Current implementation evidence: Ghif PR [#533](https://github.com/mojtaba-arvin/ghif/pull/533) merged the trusted issuer-scoped JWKS resolver at `ca3bac746fd28566b8c4ec94a9407994fe6f8423`; exact-head IDN-001..014 [run #51936395739](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395739) and disposable local product E2E [run #51936395740](https://github.com/mojtaba-arvin/ghif/actions/runs/51936395740) passed. This is disposable CI/product evidence, not production deployment acceptance. Issue #18 remains open for production issuer/key custody, actual configuration review, replica rollout, measured cache freshness/revocation, tenant-membership source and emergency-compromise evidence. Issue #12 remains the stable-v1 umbrella gate.
