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

## Still open in v39.1

- Outgoing webhooks can call internal addresses. Only members who manage webhooks can set them.
- Email provider webhooks accept forged events, which can mark contacts as bounced.
- Set your own random `SECRET_KEY`: the one in `compose.yaml` is public.
- Dependencies and the Go version are those of v39.1.
