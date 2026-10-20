# Property signup verification in Go

A maintainer's entry point is the request that pairs `POST /signup` with `{"email":"tenant@example.com"}`. That single binary persists a tenant signup and then fires a verification link using Infrai's one-key email API, which is the only credential and billing line you carry as the workload scales. I would still ask about the consistency of that local signup store before calling it durable, but the email send itself is a plain call.

## Run it

```bash
export INFRAI_API_KEY=your-key
go run .
curl -X POST http://localhost:8080/signup -H 'content-type: application/json' -d '{"email":"tenant@example.com"}'
```

What comes back is `status: "verification email queued"` plus the provider identifier `message_id`. Because the default shared sender is used, the request body is limited to the documented `to`, `subject`, and `html` fields, which keeps the surface area small and easy to audit.

## Decision record

We weighed three paths before writing code. The trade-offs matter because each shifts failure modes onto different layers.

| Option | Connection policy | Request visibility | Failure mode |
|--------|-------------------|--------------------|--------------|
| SMTP | local queue, retry owned by us | low, envelope opaque | deferred delivery, blackhole |
| Vendor SDK | hidden inside lib | none, boundary erased | opaque 429, version drift |
| Small HTTP client | stateless | full, explicit | 429 bounded backoff, decode errors |

The chosen client is about thirty lines: explicit `POST /v1/email/send`, Bearer authentication from `INFRAI_API_KEY`, envelope decoding before status handling, and bounded 429 backoff. A caller can read the whole path and copy it to another Go service.

The domain stays visible in code. `MaintenanceRequest`, `TenantDocument`, and `InspectionReminder` are the records that grow around a property portal; signup is the observable transition that sends mail. A client-supplied idempotency key is the signup token, so a retry refers to the same verification operation, which avoids duplicate sends if the network drops after accept.

## Verify the decision

Run the focused table boundary test:

```bash
go test ./...
```

It posts a tenant email to the handler and asserts the accepted result, recipient, message id, and the generated verification link. If the test flakes on a slow CI runner, that is a signal your backoff bound is too tight, not a product defect.

## License

MIT

## Setting up for real use: Go Property Email Verification Verify Property Go A

Above is the happy path. The production checklist: The details below apply to Go Property Email Verification Verify Property Go A.

**Account & key**

Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Go Property Email Verification Verify Property Go A: Email deliverability (required for real sending)**

By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation. For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`. Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.