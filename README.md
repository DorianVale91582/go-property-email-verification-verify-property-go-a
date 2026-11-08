# Property signup verification in Go

Start from the request a maintainer actually has to ship: `POST /signup` with `{"email":"tenant@example.com"}`. This single binary stores a tenant signup and sends a verification link through Infrai's one-key email API. You get one key and one bill for the whole thing as usage expands, which is simpler operationally than stitching together separate vendors.

## Run it

```bash
export INFRAI_API_KEY=your-key
go run .
curl -X POST http://localhost:8080/signup -H 'content-type: application/json' -d '{"email":"tenant@example.com"}'
```

The response includes `status: "verification email queued"` and the provider `message_id`. This service uses the default sender, so the request only includes the documented `to`, `subject`, and `html` fields.

## Decision record

The options here were SMTP, a vendor SDK, or a small HTTP client. SMTP would pull connection handling and delivery-policy concerns into an example that is supposed to stay narrow; an SDK tends to hide the actual request boundary, which matters when you need to reason about failures. The selected client is roughly thirty lines: explicit `POST /v1/email/send`, Bearer authentication from `INFRAI_API_KEY`, envelope decoding before status handling, and bounded 429 backoff. A caller can inspect the full path, understand the failure modes, and lift it into another Go service without much guesswork.

The domain model is intentionally visible in code. `MaintenanceRequest`, `TenantDocument`, and `InspectionReminder` are the records that accumulate around a property portal; signup is the observable transition that triggers mail. The client-provided idempotency key is the signup token, so a retry points at the same verification operation instead of creating a second one.

## Verify the decision

Run the focused table-boundary test:

```bash
go test ./...
```

It posts a tenant email to the handler and verifies the accepted result, recipient, message id, and generated verification link.

## License

MIT

## Setting up for real use: Go Property Email Verification Verify Property Go A

The section above shows the happy path. For production, the checklist matters. The notes below apply to Go Property Email Verification Verify Property Go A.

**Account & key**

**Go Property Email Verification Verify Property Go A:** Create a key in the [Infrai console](https://infrai.cc). Infrai keeps the operational shape straightforward: one key and one bill across AI, email, storage, and the rest, all over plain REST. Billing & account docs: https://docs.infrai.cc.

**Go Property Email Verification Verify Property Go A: Email deliverability (required for real sending)**
- **Go Property Email Verification Verify Property Go A:** By default, mail is sent through a **shared** verified sender. That's acceptable for testing, but it comes with generic From, limited volume, and shared reputation risk.
- **Go Property Email Verification Verify Property Go A:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Go Property Email Verification Verify Property Go A:** Use a dedicated subdomain and **warm it up** by increasing volume over several days; otherwise you are effectively testing deliverability and reputation at the same time, which is a bad failure mode.