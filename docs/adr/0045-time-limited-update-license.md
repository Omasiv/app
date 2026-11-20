# 0045: One-time payment for a period of updates

- Status: accepted (2026-11-20)

## Context

The app is local-first by design. Most features run on the user's device, and the product aims to avoid hosted services and their ongoing operating costs. A subscription would charge repeatedly without corresponding recurring infrastructure. Gating local capabilities would also work against the product's purpose.

## Decision

- If the app is sold, use a **one-time payment** that grants access to app updates for a defined period. It is not a subscription and does not renew automatically.
- The user may continue using the app after the update period ends. They retain access to the latest version released within their entitlement; later releases require a new one-time purchase or renewal.
- Do not gate locally executed capabilities solely to create a paid tier. Core editing, publishing, local search, Reader, validation, and other local workflows remain available without an active update entitlement.
- Keep the license check compatible with offline use. Expiration may stop access to newer releases, but must not disable installed app functionality or access to user data.
- The commercial model is optional and independent of hosting. Do not introduce a subscription or require a hosted account for local use.

## Consequences

- Before implementing licensing, choose the update period, price, release/version policy, grace handling for delayed releases, and a license delivery and recovery flow.
- Release checks need a clear version entitlement model and should not phone home during normal app use. The app must remain usable indefinitely without network access to a license service.
- If future paid services incur ongoing costs, evaluate them separately; this decision does not authorize a subscription or make existing local workflows dependent on those services.
