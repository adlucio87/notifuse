# Changes in this fork

Based on Notifuse v39.1 (AGPL-3.0). Modified since 26 December 2026. The whole fork stays under the AGPL-3.0, see
[LICENSE](LICENSE).

The fixes below were written from the public descriptions of the problems. **Never copy code from Notifuse v40 or
later**: it is under the Business Source License.

## Security

- **Tracked links.** Their key is derived from `SECRET_KEY` instead of being in the source code, so only the instance
  can write a link that redirects. An unsigned `/visit?url=` link shows a page that names the destination, and records
  no click. Links in emails sent by an unmodified v39.1 no longer open.
- **Data in emails.** Every Liquid output is HTML-escaped in the body of an email, and is never read as Liquid again.
  For data that is meant to be HTML use the new `raw` filter: `{{ global_feed.html | raw }}`. Subjects are plain text
  and are not escaped.
- **Console.** Template content is sanitized before it is shown, previews run in a sandbox without access to the
  session, and the page visited by a contact opens in a restricted frame, only if it is a web address.

- **Outgoing webhooks.** Webhook subscriptions and the webhook step of an automation cannot reach private, loopback or
  link-local addresses. With `ENVIRONMENT=development` they can, for a receiver on localhost.
- **Events from email providers.** The endpoint is public, so an event is believed only when it names an email that was
  sent to that address. Any other is ignored: nobody can mark a contact as bounced. The body is limited to 5 MiB.
- **Compose file.** `SECRET_KEY` has no public default any more, and the database is published on 127.0.0.1 only.
- **Dependencies.** Go 1.27, Alpine 3.25, Node 24 and the Go modules reported by `govulncheck` are updated.

## Still open

- An address that received an email can report a bounce or a complaint about itself: the requests of the providers are
  not signed.
- npm reports `domutils`, `katex` (console) and `zod` (notification center), which have no compatible fix yet.
- The `telemetry` module, the collector of the Notifuse project, is not updated. An installation does not use it.
