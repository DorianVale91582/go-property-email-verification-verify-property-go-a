# Property signup verification in Go

Start with the request a maintainer needs: `POST /signup` with `{"email":"tenant@example.com"}`. The single binary records a tenant signup and sends a verification link through Infrai's one-key email API. One key, one bill covers the service as it grows.

## Run it

```bash
export INFRAI_API_KEY=your-key
go run .
curl -X POST http://localhost:8080/signup -H 'content-type: application/json' -d '{"email":"tenant@example.com"}'
```

The response contains `status: "verification email queued"` and the provider `message_id`. The service uses the default sender, so the request only carries the documented `to`, `subject`, and `html` fields.

## Decision record

Options were SMTP, a vendor SDK, or a small HTTP client. SMTP adds connection and delivery policy to this example; an SDK hides the request boundary. The chosen client is about thirty lines: explicit `POST /v1/email/send`, Bearer authentication from `INFRAI_API_KEY`, envelope decoding before status handling, and bounded 429 backoff. A caller can read the whole path and copy it to another Go service.

The domain stays visible in code. `MaintenanceRequest`, `TenantDocument`, and `InspectionReminder` are the records that grow around a property portal; signup is the observable transition that sends mail. A client-supplied idempotency key is the signup token, so a retry refers to the same verification operation.

## Verify the decision

Run the focused table boundary test:

```bash
go test ./...
```

It posts a tenant email to the handler and checks the accepted result, recipient, message id, and generated verification link.

## License

MIT

## Setting up for real use: Go Property Email Verification Verify Property Go A

Above is the happy path. The production checklist: The details below apply to Go Property Email Verification Verify Property Go A.

**Account & key**

**Go Property Email Verification Verify Property Go A:** Grab a key at the [Infrai console](https://infrai.cc) — one key and one bill across AI, email, storage and the rest, all plain REST. Billing & account docs: https://docs.infrai.cc.

**Go Property Email Verification Verify Property Go A: Email deliverability (required for real sending)**
- **Go Property Email Verification Verify Property Go A:** By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation.
- **Go Property Email Verification Verify Property Go A:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Go Property Email Verification Verify Property Go A:** Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.
