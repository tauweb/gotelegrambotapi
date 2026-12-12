# Compatibility

- **Go:** the minimum is Go 1.23. CI is configured to check that line and
  the current stable Go release.
- **Telegram:** the pinned schema targets Bot API 10.5. Generated coverage
  means methods and model shapes are present; it is not a guarantee that
  all operations were exercised against a live server.
- **Versioning:** until the first stable release, minor `0.x` releases may
  change public Go signatures when Telegram changes its API or a model is
  corrected. Check the changelog and run your own tests before upgrading.
- **Forward compatibility:** unknown update fields at the top level and
  unknown union variants are preserved. Other unrecognized model fields
  are tolerated but are not guaranteed to survive re-encoding.
- **Older servers:** newer methods and fields may not work on older
  self-hosted Bot API servers. Use the API errors or `Call` as appropriate;
  the client does not negotiate versions or rewrite payloads.
- **Delivery:** the library does not automatically retry unsafe requests.
  Keep handlers idempotent and run only one polling consumer for a token.
  Installing or removing a webhook is a separate, explicit operation.

The module is independent of BotBender. Consumers moving from another
SDK should adapt at their Telegram boundary rather than assuming matching
Go models, option types, or error behavior.
