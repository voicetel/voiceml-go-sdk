# Changelog

All notable changes to the VoiceML Go SDK are recorded here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions
follow [Semantic Versioning](https://semver.org/). Earlier releases are
described on the [GitHub Releases](https://github.com/voicetel/voiceml-go-sdk/releases)
page.

## [0.9.25] - 2027-01-02

This source-only update tracks canonical OpenAPI 0.9.25.

### Changed

- Updated the SDK version metadata and source snapshot assertions to 0.9.25.
- Synchronized the vendored public OpenAPI fixture with canonical 0.9.25
  (canonical snapshot SHA-256 `39ff1d105e50da0d04ead719b9fb1c06e90fe6fb63c8c2287df3b3fff280881e`;
  vendored fixture SHA-256 `8bbf111270a6b96bef207a575af55cb628ae8202ba4e83ef6baa8f373e0970fc`),
  covering 207 paths and 366 operations. `ConversationsV1ServiceWebhookConfiguration.method`
  is now nullable (`type: [string, "null"]`, enum `[GET, POST, null]`).
- The canonical snapshot also contains the previously unexposed
  `meetingProvider.fetch` and `rtcTurnProvider.fetch` diagnostic reads and the
  SIP domain update `DomainName` field. They remain unexposed by this source-only
  fan-out; no runtime operation was added. The nullable webhook `method` response
  field is the only model shape change.

## [0.9.24] - 2027-01-01

This source-only update tracks canonical OpenAPI 0.9.24.

### Changed

- Updated the SDK version metadata and source snapshot assertions to 0.9.24.
- Synchronized the vendored public OpenAPI fixture with canonical 0.9.24
  (canonical snapshot SHA-256 `1b13ef740d5339fbc88f347c3b9e45e3645651fa9f03b093f019736fdc95472d`;
  vendored fixture SHA-256 `631a020674312d4bbea913a4deee2c268c16b4596fa13691756e5877dc30e2ec`),
  covering 207 paths and 366 operations. The Balance operation and field
  descriptions now reflect carrier-billing live values and the 0.00/USD
  fallback stubs.
- The canonical snapshot also contains the previously unexposed
  `meetingProvider.fetch` and `rtcTurnProvider.fetch` diagnostic reads and the
  SIP domain update `DomainName` field. They remain unexposed by this source-only
  fan-out; no runtime operation or request/response model was changed.

## [0.9.22] - 2026-12-26

This release includes the canonical 0.9.22 API changes.

### Added

- `SIPMessageWaiting` and `UpdateSIPMessageWaitingParams`, with
  `SIPDomainsService.FetchMessageWaiting`, `UpdateMessageWaiting` and
  `DeleteMessageWaiting` for the VoiceML extension
  `GET`/`POST`/`DELETE /2010-04-01/Accounts/{AccountSid}/SIP/Domains/{DomainSid}/MessageWaiting/{Username}.json`
  (`sip_message_waiting.fetch`, `sip_message_waiting.update`,
  `sip_message_waiting.delete`). POST takes optional `NewMessages` and
  `OldMessages` (whole numbers 0-99999; at least one) and answers 201 on the
  first report and 200 after; DELETE answers 204. Twilio has no message-waiting
  indication for SIP registrations.

### Changed

- Synchronized the vendored public OpenAPI fixture with canonical 0.9.22
  (canonical snapshot SHA-256 `3c3a1f2c93ff9c1ac8c3fd2fec95cdf1da0bf1ed0627dbb9bba347ac02886266`;
  vendored fixture SHA-256 `2475aaa684b36d134e0a7fec817b881ef3a1d55ff48561fa0ebdf1d6db12624b`),
  covering 205 paths and 364 operations.

## [0.9.21] - 2026-12-25

This release includes the canonical 0.9.21 API changes.

### Added

- `VoiceV2RecordingConfigurationsService` (`Client.VoiceV2RecordingConfigurations`)
  with `Create`, `Fetch`, `List`, `Update` and `Delete` for the Voice v2 Recording
  Configurations resource (`POST`/`GET` `/v2/Configurations/Recording` and
  `GET`/`PUT`/`DELETE` `/v2/Configurations/Recording/{IdOrUniqueName}`,
  `voice.v2.recordingConfigurations.*`) on the default host with JSON bodies:
  create returns 201; list returns `{content, meta}` with `pageSize` and
  `pageToken` query parameters; fetch by id or unique_name; update is a full
  replace by id; delete by id answers 204. Canonical refusals surface as
  `*APIError` (`20001`, `46001`, `46002`, `46004`, `46007`, `20422`, `20004`, code 400).

### Changed

- Synchronized the vendored public OpenAPI fixture with canonical 0.9.21
  (canonical snapshot SHA-256 `08a01232fad6d3ee6d64f2e942b57b9b8e1de25ea8f6cac6e9dbee6640c07018`;
  vendored fixture SHA-256 `dc90b51a09f7e524ef03901327b356a29221bc6bad7427c14e0e2e88228a5c69`),
  covering 204 paths and 361 operations.

## [0.9.20] - 2026-12-24

This release includes the canonical 0.9.20 API changes.

### Added

- `SIPCredentialListsService.DeleteProvisionCode` for
  `DELETE /SIP/CredentialLists/{CredentialListSid}/Credentials/{Sid}/ProvisionCodes/{ProvisionCodeSid}.json`
  (`sip_credentials.provision_codes.delete`), taking no body and answering 204 on
  success and the canonical 404/401/429/500/503 errors. Revoking a code does not
  rotate the SIP password or disconnect a redeemed phone.

### Changed

- Synchronized the vendored public OpenAPI fixture with canonical 0.9.20
  (canonical snapshot SHA-256 `7f67ea08224056f2c0c42935ed27a88c308690185a56cbe253c75d6408599dda`;
  vendored fixture SHA-256 `d1db8af1c775f0d4820dc42275024baf17533f60e616cb04aa92a5752fbf0260`),
  covering 202 paths and 356 operations.

## [0.9.19] - 2026-12-23

This release includes the canonical 0.9.19 API changes.

### Changed

- Service-scoped Bindings list now accepts repeatable `BindingType` and `Identity`
  query parameters, encoded as repeated form fields.
- Conversations error and 202 responses are documented more precisely.
- Synchronized the vendored public OpenAPI fixture with canonical 0.9.19
  (canonical snapshot SHA-256 `a6522c9861e87cfa445d066b4669bf15bcba15aa58a0580cdf0ec21740771406`;
  vendored fixture SHA-256 `c205ab88f6a5c0c87e91be1a92cfa1873145963c22f244277c674f076030ea00`),
  covering 201 paths and 355 operations.

## [0.9.18] - 2026-12-23

This release includes the canonical 0.9.18 API changes.

### Changed

- Messaging Service `inbound_request_url`, `fallback_url`, and `status_callback`
  are nullable until a request names them.
- Messaging Service responses now include `links` and
  `us_app_to_person_registered`.
- Synchronized the vendored public OpenAPI fixture with canonical 0.9.18
  (canonical snapshot SHA-256 `fc6d20a8236c8d7811d8d9248cab55c6265654582e135c7bdc02adbe6cd5a47c`;
  vendored fixture SHA-256 `ef341c7028efe37568ae24e171aec9a6c1df06e9ef29768dad10357c26084eb1`),
  covering 201 paths and 355 operations.

## [0.9.17] - 2026-12-22

Built against canonical OpenAPI 0.9.17 (201 paths, 355 operations).

### Changed

- Archive deletion (`DELETE /v1/Archives/{Date}/Calls/{Sid}`) is documented as
  asynchronous: a 204 acknowledges the deletion and the archive files are
  rewritten asynchronously. The operation also documents a 503 response when
  archive deletion is not configured on the deployment.
- `GET /v1/Exports/Calls/Days` documents a 404 response when the deployment has
  no exported-day store.

## [0.9.16] - 2026-12-22

Built against the canonical VoiceML OpenAPI 0.9.16 (201 paths, 355 operations;
canonical snapshot SHA-256 7c12f4e936b6905174dfcddd998a8d61d9882e025eb0220715269d88f8e8eff1;
vendored fixture SHA-256 83f186d65a77fd566070c725fceb89ac23855bd47ebb48d4918a760928cefd2e
after the established public base-URL substitution). This release includes the SDK-visible changes
introduced in OpenAPI 0.9.14, 0.9.15 and 0.9.16.

### Added

- `FetchMessageChannelMetadata` and `FetchServiceMessageChannelMetadata` fetch account- and
  service-scoped Message ChannelMetadata into the typed
  `ConversationsV1ConversationMessageChannelMetadata` model on the Conversations host.
- `FetchServiceUserConversation`, `UpdateServiceUserConversation` and
  `DeleteServiceUserConversation` operate on
  `/v1/Services/{ChatServiceSid}/Users/{UserSid}/Conversations/{ConversationSid}`. Updates use
  `UpdateServiceUserConversationRequest`, with optional `LastReadMessageIndex`,
  `LastReadTimestamp` and `NotificationLevel` fields, and return
  `ConversationsV1ServiceUserConversation`.
- Account- and service-scoped Conversation webhook create and update requests support repeated
  `Configuration.Filters` and `Configuration.Triggers` plus `Configuration.ReplayAfter`. Their
  dotted form names and value types match the API contract; updates accept `ReplayAfter` too.

### Breaking changes

- `ConversationsV1ConversationMessageReceipt.Status` and
  `ConversationsV1ServiceConversationMessageReceipt.Status` are now `*string`, preserving an API
  `null` distinctly from an empty status.
- `ConversationsV1ConfigAddressList.Addresses` is replaced by `AddressConfigurations`, decoded
  from the required `address_configurations` response property.

### Changed

- The SIP provisioning-code schema uses the valid `AB23-CDEF` example and documents its
  nine-character minimum/maximum length and allowed-character pattern.
- Contract expectations now cover all 355 operations across 201 paths. Exactly 55 operations
  continue to declare `Idempotency-Key` support.

## [0.9.13] - 2026-12-22

Built against the canonical VoiceML OpenAPI 0.9.13 (198 paths, 350 operations;
canonical snapshot SHA-256 ea1344b9994190cd4c3047341c7a217283b16978b6412d8f56030abd24395612;
vendored fixture SHA-256 79b6c6271105f9f098c0a331694043863eadebcf0de548618be04c15b71aba82
after the established public base-URL substitution).

### Added

- `SIPCredentialListsService.CreateProvisionCode` for
  `POST /SIP/CredentialLists/{CredentialListSid}/Credentials/{Sid}/ProvisionCodes.json`.
  This VoiceML extension mints a single-use 30-day device activation code and decodes the
  201 response into `SIPProvisionCode`. `CreateSIPProvisionCodeParams.Domain` accepts a bare
  label or a full `<label>.vml.voice.tel` name, and `WithIdempotencyKey` supplies the optional
  `Idempotency-Key` header.

## [0.9.12] - 2026-12-21

Built against the canonical VoiceML OpenAPI 0.9.12 (197 paths, 349 operations;
canonical snapshot SHA-256 3cb336e0cd924800f115af7d96371df3162a150b580ff4475e35befb3206d139,
fixture SHA-256 d299809f…).

### Added

- `VoiceV1Service.DeleteArchivedCall` for `DELETE /v1/Archives/{Date}/Calls/{Sid}`.
  It deletes only the archived Bulk Export record; unknown calls and repeated
  deletion are idempotent `204` responses.
- `VoiceV1Service.ListExportDays` and `VoiceV1Service.FetchExportDay` for
  `GET /v1/Exports/Calls/Days` and `GET /v1/Exports/Calls/Days/{Day}`. The fetch
  follows the presigned gzip JSON-lines redirect without forwarding credentials.

## [0.9.11] - 2026-12-21

Built against the canonical VoiceML OpenAPI 0.9.11 (346 operations;
callBroadcast 05fcfa40, fixture SHA-256 0798892b…), including the 0.9.10
Message Feedback contract update.

### Added

- `UpdateCallParams.TimeLimit` for POST /Calls/{sid}: optional integer that
  re-arms the call's maximum duration from answer; `-1` removes the cap.
- `CreateParticipantParams.Byoc` for conference participant create: optional
  BYOC trunk SID used when `To` is a telephone number.

### Changed

- `CreateMessageFeedbackParams.Outcome` is now a required `string` (was
  `*string`). Message Feedback create answers 200; a missing or invalid
  `Outcome` is 400/70002 or 400/20001, and an unknown message is 400/code 0.
- Documentation updates for Call `Byoc`/`AsyncAmd` and Stream/Siprec/
  Transcription `Track`.

## [0.9.9] - 2026-12-20

Built against the canonical VoiceML OpenAPI 0.9.9 (346 operations;
callBroadcast 05ac138d). The only SDK-visible change from 0.9.8 is a new
recording-create request field.

### Added

- `StartRecordingParams.Trim` for POST /Calls/{sid}/Recordings: `trim-silence`
  trims leading and trailing silence from the finished recording. The REST
  default is `do-not-trim` (unlike the `<Record>` TwiML verb); any other value
  trims nothing.

## [0.9.8] - 2026-12-20

Built against the canonical VoiceML OpenAPI 0.9.8 (346 operations;
callBroadcast 1c81e1fa, fixture SHA-256 fb28d1cd…). Version 0.9.7 was never
released; everything prepared for it (the corrected request fields and the
nullable response fields below) ships in 0.9.8, together with the Pricing
change under "Changed".

### Breaking changes

- Response fields the OpenAPI document declares nullable (`type: [T,
  "null"]`) are now pointers: 281 struct fields across the response models,
  including `Sid`, `AccountSid`, `DateCreated`, `DateUpdated`, `URI` and
  `APIVersion` on most resources, and `NextPageURI` / `PreviousPageURI` on
  the `/2010-04-01` `Page` envelope. A `nil` value means the server sent
  `null` (or omitted the field). Read them with the new `StringValue`,
  `BoolValue`, `IntValue` or generic `Value` helpers, for example
  `voiceml.StringValue(call.Sid)`. A spec-driven test now fails if a
  nullable response field cannot hold null.
- `NotificationsService.Get` and `CallsService.GetNotification` return
  `*NotificationFetch`, which embeds `Notification` and adds
  `RequestVariables`, `ResponseBody` and `ResponseHeaders`.

### Added

- Participants create: `Beep`, `WaitURL`, `WaitMethod`, `MaxParticipants`,
  `ConferenceRecord`, `ConferenceTrim`, `ConferenceRecordingStatusCallback`,
  `ConferenceRecordingStatusCallbackMethod`,
  `ConferenceRecordingStatusCallbackEvent` (repeated keys), `Record`,
  `RecordingChannels`, `RecordingTrack`, `RecordingStatusCallback`,
  `RecordingStatusCallbackMethod`, `Trim`, `MachineDetection`,
  `MachineDetectionTimeout`, `MachineDetectionSpeechThreshold`,
  `MachineDetectionSpeechEndThreshold`, `MachineDetectionSilenceTimeout`,
  `AmdStatusCallback`, `AmdStatusCallbackMethod`.
- Participants update: `AnnounceURL`, `AnnounceMethod`, `HoldURL`,
  `HoldMethod`, `BeepOnExit`, `EndConferenceOnExit`.
- `ConferencesService.Update` with `UpdateConferenceParams` (`Status` is
  optional; `AnnounceURL`, `AnnounceMethod`). `End` is unchanged.
- IncomingPhoneNumbers create and update: `VoiceCallerIDLookup`. The
  Local / Mobile / TollFree creates (`CreateTypedIncomingPhoneNumberParams`)
  take the full voice, SMS and status-callback routing set.
- `RecordingsService.DownloadAudioWithParams` with `RecordingAudioParams`
  (`RequestedChannels`).
- `UpdateAccountParams.RetentionBackupEnabled` and Messaging Service
  create / update `AdvancedOptOut` (VoiceML extensions).
- `V1PageParams.Page` and `PageToken`, and the same pair on
  `ListParticipantConversationsParams`,
  `ListServiceParticipantConversationsParams` and
  `ListServiceBindingsParams`, for the `/v1` and `/v2` lists that declare
  them. The Assistants lists declare `PageSize` only and keep sending it
  alone.
- `Application.PublicApplicationConnectEnabled`.
- `WithIdempotencyKey` / `IdempotencyKeyFromContext`: the optional
  `Idempotency-Key` header on the 54 operations that declare it (every
  `/2010-04-01` POST except the SIP Domain recording update). The retry
  policy is unchanged.
- Usage Records `category` and the `Category` filter are open strings.

### Changed

- Queue `MaxSize` documentation: the default is 1000 and the maximum 5000.
- Pricing v1 phone number country (`PricingPhoneNumberCountry`, returned by
  `Pricing.V1.PhoneNumbers.Countries.Fetch`): `country`, `iso_country`,
  `phone_number_prices`, `price_unit` and `url` are now declared nullable.
  An `IsoCountry` with no pricing data answers 200 with all five fields
  `null`, not a 404; the SDK returns that body with every field `nil` (the
  four strings are pointers, `PhoneNumberPrices` a nil slice).

## [0.9.5] - 2026-10-21

### Added

- Calls create (`CreateCallParams.TimeLimit`): max call duration in
  seconds. An explicit `0` or a value above `14400` is rejected
  server-side; a negative value disables the limit.
- Participants create (`CreateParticipantParams.ConferenceStatusCallback`,
  `ConferenceStatusCallbackMethod`, `ConferenceStatusCallbackEvent`): the
  participant's conference lifecycle webhook.
- Conference recordings update (`UpdateRecordingParams.PauseBehavior`):
  `skip` / `silence` with `Status="paused"`, mirroring the call-scoped
  recording update.
- Applications create/update (`ApplicationParams.SmsURL`, `SmsMethod`,
  `SmsFallbackURL`, `SmsFallbackMethod`, `PublicApplicationConnectEnabled`):
  the inbound-SMS webhook configuration and the public application connect
  toggle.
- Messages create (`CreateMessageParams.SendAt`, `ScheduleType`): schedule
  a message for a future UTC time. `SendAt` takes RFC 3339 (the new `Time`
  helper formats a `time.Time` in UTC), `ScheduleType` is `"fixed"` only,
  and both require `MessagingServiceSid`.
- Call transcriptions start (`StartTranscriptionParams.SpeechModel`,
  `EnableAutomaticPunctuation`, `IntelligenceService`).

Note: `StartTranscriptionParams.StatusCallback` is renamed
`StatusCallbackURL` (sending `StatusCallbackUrl`); the old name was never
applied server-side.

## [0.9.4] - 2026-10-21

### Added

- IncomingPhoneNumbers create/update could not set `VoiceApplicationSid`,
  `StatusCallback` or `StatusCallbackMethod`; OutgoingCallerIds create could
  not set `CallDelay`, `Extension`, `StatusCallback` or
  `StatusCallbackMethod`.

## [0.9.3] - 2026-10-18

### Breaking changes

Removed endpoints. The server answers these with 405 Method Not Allowed
(code 20004); the paths now only accept POST, so the start/stop methods stay:

- `CallsService.ListStreams` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Streams.json`
- `CallsService.GetStream` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Streams/{Sid}.json`
- `CallsService.ListSiprec` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Siprec.json`
- `CallsService.GetSiprec` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Siprec/{Sid}.json`
- `CallsService.ListTranscriptions` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Transcriptions.json`
- `CallsService.GetTranscription` — `GET /2010-04-01/Accounts/{AccountSid}/Calls/{CallSid}/Transcriptions/{Sid}.json`
- The `StreamList` and `SiprecList` types are removed. `TranscriptionList` now
  lists post-recording `Transcription` items (`GET …/Transcriptions.json` and
  `GET …/Recordings/{RecordingSid}/Transcriptions.json`).

Request changes:

- `GET …/Calls.json`: `ListCallsParams.StartTimeGte` / `StartTimeLte` are
  removed; they sent `StartTime>=` / `StartTime<=`, which the API does not
  declare. Use `StartTimeGt` / `StartTimeLt` (`StartTime>` / `StartTime<`).
- `POST …/Messages.json`: `CreateMessageParams.Body` is now `*string`, and a
  message needs `Body` or `MediaURL` (otherwise `Create` returns
  `*ValidationError` without sending).
- `POST …/IncomingPhoneNumbers/{Local,Mobile,TollFree}.json`: `CreateLocal`,
  `CreateMobile` and `CreateTollFree` take `CreateTypedIncomingPhoneNumberParams`
  (PhoneNumber, VoiceURL, VoiceMethod) and no longer send `VoiceFallbackUrl` /
  `VoiceFallbackMethod`, which those endpoints do not accept. `ListLocal`,
  `ListMobile` and `ListTollFree` take `*ListIncomingPhoneNumbersParams`
  (`ListTypedIncomingPhoneNumbersParams` remains as a deprecated alias).
- `POST …/Calls/{CallSid}/Recordings/{Sid}.json`: `CallsService.UpdateRecording`
  takes `UpdateCallRecordingParams` (adds `PauseBehavior`).
  `ConferencesService.UpdateRecording` keeps `UpdateRecordingParams`.
- `POST …/Calls/{CallSid}/UserDefinedMessages.json`:
  `SendUserDefinedMessage(ctx, callSid)` drops its payload argument and sends
  an empty form instead of JSON, as the spec declares. The server answers 501.
- `GET …/SIP/Domains.json`, `…/SIP/CredentialLists.json`,
  `…/SIP/IpAccessControlLists.json` and
  `…/SIP/IpAccessControlLists/{Sid}/IpAddresses.json`: the list methods take
  `ListSIPParams` (adds `FriendlyName`, embeds `ListPageParams`).
- `POST /2010-04-01/Accounts/{Sid}.json` (new `Accounts.Update`) is sent as
  JSON so an empty `AllowCidr` list can clear the allow-list.
- Path parameters are percent-encoded (`+` → `%2B`, `/` → `%2F`, `?` → `%3F`,
  space → `%20`, …) and an empty, `.` or `..` parameter returns
  `*ValidationError` before anything is sent. Previously an empty SID was
  dropped from the path (`Calls.Get(ctx, "")` requested `GET …/Calls.json`),
  and Pricing numbers were query-escaped (space became a literal `+`).
- The `.json` suffix is always appended to JSON routes; a SID ending in
  `.json` is no longer special-cased.

Pagination:

- `Iterate` on Calls, Conferences, Queues and Recordings returns a lazy
  `*Pager[T]` instead of `([]T, error)`. It follows each page's
  `next_page_uri` verbatim (with its `PageToken`) instead of incrementing
  `Page`, which never terminated on Calls and Conferences and failed with 400
  on page 2 of Messages and Recordings.
- `Page.NumPages` and `Page.Total` are removed; the server does not send them.
- `RecordingList`, `IncomingPhoneNumbersList`, the notification list and the
  call-event list now embed `Page` (for example `RecordingList.Page` is the
  envelope, not `*int`; use `RecordingList.Page.Page` for the page number).

Response models:

- Conversations v1 objects the spec leaves untyped are `map[string]any`
  (`media` items are `[]map[string]any`) instead of `map[string]string`, so
  numbers and nested objects decode: `timers`, `links`, `bindings`,
  `delivery`, `media`, `messaging_binding`, `participant_messaging_binding`,
  `conversation_timers`, `configuration`, `auto_creation` and the service
  notification sub-objects.
- Notifications are typed: `NotificationsService.Get` and
  `CallsService.GetNotification` return `*Notification` (was
  `map[string]any`); the lists return `*NotificationList` and
  `CallsService.ListEvents` returns `*CallEventList` of `CallEvent`.
  `NotificationsList` and `EventsList` remain as deprecated aliases.
- Fields the server does not send are removed: `Stream.APIVersion`,
  `Stream.DateCreated`, `SiprecSession.APIVersion`, `SiprecSession.DateCreated`,
  `SiprecSession.ConnectorName`, `CallTranscription.APIVersion`,
  `CallTranscription.DateCreated`, `CallTranscription.LanguageCode`,
  `CallTranscription.TranscriptionEngine`, `Participant.APIVersion`,
  `QueueMember.AccountSid` and `Application.StatusCallbackEvent` (still a
  request parameter).

Errors and transport:

- `APIError.Code` is an `int` (was `any` holding `int64` or `string`;
  numeric strings are parsed). `APIError` gains `Status` and `RetryAfter`.
- A 2xx body that cannot be decoded returns `*DecodeError`, which wraps the
  `encoding/json` error, instead of an `*APIError` labelled "non-JSON".
- `ConfigurationError.Error()` is prefixed with `voiceml: `.
- POST requests are no longer retried on 500/502/503/504, read timeouts or
  connection resets (see Fixed). `Retry-After` above 60 s is returned to the
  caller instead of being waited out.
- `Diagnostics.Health` makes a single attempt.
- `NewClient` rejects a negative `Timeout` and base URLs that are not
  absolute http(s) URLs, or that carry a query, fragment or credentials.
- The SDK sends with a copy of `ClientOptions.HTTPClient` whose redirect
  policy drops `Authorization` once a redirect leaves the API host and
  refuses https→http redirects. `GetAudio` sends `Accept: audio/*, */*` and
  reads at most 1 GiB (use `DownloadAudio` to stream).

### Fixed

- Iterators never terminated (Calls, Conferences) or failed on page 2
  (Messages, Recordings): they now follow `next_page_uri`.
- `POST /Calls`, `POST /Messages` and every other create were retried on
  5xx and on client timeouts with the default settings, which could place
  duplicate calls or send duplicate messages. POST is now retried only on
  429 and when the connection could not be established.
- `Retry-After` HTTP-dates were ignored and numeric values were uncapped
  (`3600` slept an hour; `Inf` retried immediately). Both forms are parsed,
  non-finite and negative values are ignored, and the wait is capped at 60 s.
  Backoff without `Retry-After` uses full jitter (0.5 s base, 8 s cap).
- Path parameters could rewrite the request path or query (`a?Foo=1`,
  `a#frag`, `a/b`, `../`); they are now percent-encoded.
- `messages.create` could not send `MediaUrl` (MMS), `StatusCallbackMethod`
  or `ValidityPeriod`.
- IncomingPhoneNumbers create/update could not set `SmsUrl`, `SmsMethod`,
  `SmsFallbackUrl`, `SmsFallbackMethod` or `SmsApplicationSid`; the lists
  could not filter by `FriendlyName`, `Beta` or `Origin`.
- Applications create/update could not set `MessageStatusCallback` or
  `SmsStatusCallback`; `Application` lacked `message_status_callback`,
  `sms_status_callback` and `sms_url` / `sms_method` / `sms_fallback_url` /
  `sms_fallback_method`.
- `callRecordings.create` could not set `RecordingTrack`; `callRecordings.update`
  could not set `PauseBehavior`; `Recording` lacked `track`.
- SIP Domain, CredentialList, IpAccessControlList and IpAddress lists could
  not filter by `FriendlyName`.
- `IncomingPhoneNumber` lacked `subresource_uris`; `MessagingService` lacked
  `advanced_opt_out`; the notification and event lists lacked `start`,
  `end`, `first_page_uri`, `next_page_uri` and `previous_page_uri`.
- Conversations messages whose `media` or `delivery` carried numbers or
  nested objects failed to decode.
- Decode errors on 2xx responses discarded the underlying error.
- Response bodies were read without a size limit; JSON responses are now
  limited to 32 MiB and downloads stream.
- Diagnostics required credentials to construct a client although the
  endpoints are unauthenticated, and the spec fetch could only return JSON;
  `NewDiagnosticsService` needs no credentials, `OpenAPIYAML` / `OpenAPIYML`
  fetch the YAML forms, and a 503 from `/health` maps to `ErrServer`.

### Added

- 4 operations documented in the final 0.9.2 OpenAPI revision, bringing
  coverage to 333 of the 333 operations in the OpenAPI document:
  - `MonitorAlerts.List` / `MonitorAlerts.Fetch`
    (`GET /v1/Alerts`, `GET /v1/Alerts/{Sid}`) — Monitor v1 failure
    events across calls and messaging, with the `/v1` `meta` envelope
    (`Client.NextPage` applies; `LogLevel` / `StartDate` / `EndDate`
    filters)
  - `Messages.CreateFeedback`
    (`POST …/Messages/{Sid}/Feedback.json`) — delivery feedback
    (`Outcome`: `confirmed` / `unconfirmed`)
  - `Accounts.RotateKey` (`POST …/Accounts/{AccountSid}/RotateKey.json`)
    — generates a new API key; the previous key stops working
    immediately. The response (`AccountWithKey`) carries the key exactly
    once and redacts it from `String` / `GoString` output
- 36 operations:
  - `Accounts.Fetch` / `Accounts.Update` (`GET`/`POST /2010-04-01/Accounts/{Sid}.json`;
    a concurrent update returns 409, code 20409: `IsConflict`)
  - `Balance.Fetch` (`GET …/Balance.json`)
  - `OutgoingCallerIDs.List` / `Iterate` / `Create` / `Fetch` / `Update` / `Delete`
  - `Messages.ListMedia` / `IterateMedia` / `FetchMedia` / `DeleteMedia`
  - `Exports.List` / `Exports.Download` (`GET …/Exports/{Date}`, streamed)
  - `Transcriptions.List` / `Iterate` / `Fetch` / `Delete` (account-wide)
  - `Recordings.ListTranscriptions` / `IterateTranscriptions` /
    `FetchTranscription` / `DeleteTranscription`
  - `Conferences.StartRecording` (`POST …/Conferences/{ConferenceSid}/Recordings.json`)
  - `Diagnostics.OpenAPIYAML` / `OpenAPIYML`
  - `UsageRecords.List` plus `ListAllTime`, `ListDaily`, `ListLastMonth`,
    `ListMonthly`, `ListThisMonth`, `ListToday`, `ListYearly`,
    `ListYesterday` (each with an `Iterate…` twin)
  - `SIP.Registrations.List` / `Iterate`
  - `MessagingV1.Services.ListPhoneNumbers` / `CreatePhoneNumber` /
    `FetchPhoneNumber` / `DeletePhoneNumber` (messaging host)
- `Pager[T]` (`Next`, `Current`, `Err`, `PagesFetched`; `All` on Go 1.23+
  for range-over-func) and `Iterate…` methods on the /2010-04-01 lists:
  calls, applications, conferences and participants, queues and members,
  messages and media, notifications, call events, recordings (account, call
  and conference), transcriptions, incoming phone numbers (all four lists),
  outgoing caller IDs, usage records (every window), and SIP domains,
  credential lists and credentials, IP access control lists and addresses,
  and registrations. The SIP domain-mapping lists page with `Client.NextPage`.
- `Client.NextPage` to fetch the page after a list or a `/v1` `Meta`, and
  `HasNextPage` on both envelopes. Next links are followed only on the host
  that served the page (`*PaginationError` otherwise).
- Webhook signature validation: `RequestValidator`, `NewRequestValidator`,
  `ValidateRequest`, `ComputeSignature`, `SignatureHeader`.
- `NewDiagnosticsService` for health checks and spec fetches without
  credentials.
- `RecordingsService.DownloadAudio` and the `Download` type for streamed
  binary responses.
- Error types `ValidationError`, `DecodeError` and `PaginationError`;
  sentinels `ErrMethodNotAllowed`, `ErrTimeout` and `ErrInsecureRedirect`;
  helpers `IsConflict`, `IsTransport` and `IsTimeout`; `MaxRetryAfter`.
- `voiceml.Date` to format date-only filters as `YYYY-MM-DD`.
- `CreateMessageParams.MediaURL`, `ValidityPeriod`, `StatusCallbackMethod`;
  `StartRecordingParams.RecordingTrack`; `ListIncomingPhoneNumbersParams`
  `FriendlyName`, `Beta`, `Origin`; typed `Notification`, `CallEvent`,
  `Account`, `Balance`, `OutgoingCallerID`, `ValidationRequest`,
  `MessageMedia`, `Transcription`, `Export`, `UsageRecord`,
  `SIPRegistration` and `MessagingServicePhoneNumber` models.

### Security

- Credentials are never sent to another host: redirects drop
  `Authorization` once they leave the original scheme and host (including
  subdomains), https→http redirects are refused, and pagination links are
  followed only on the host that served the page.
- `ClientOptions`, `Client` and `RequestValidator` redact the API key in
  `fmt` (`%v`, `%+v`, `%#v`, `%s`), JSON and `log/slog` output.
- The default HTTP client requires TLS 1.2 or later.
- CI adds `gofmt`, `go vet`, `staticcheck` and the race detector, tests the
  `go.mod` floor (Go 1.21) and the current stable Go, and runs gosec
  (advisory, SARIF artifact) and govulncheck (fatal) in
  `.github/workflows/security-scan.yml`.

### Docs

- README rewritten: correct operation count (333 of 333), credentials
  (your VoiceML AccountSid and API key; Twilio-issued credentials do not
  work), the retry and `Retry-After` policy, pagination without `total`,
  webhook validation, downloads, diagnostics without credentials and a
  complete resource table. Every Go snippet is compiled by the test suite,
  and runnable package examples are in `example_test.go`.
- SECURITY.md lists 0.9.x as supported and documents the retry, redirect,
  pagination and redaction behaviour.
- Example phone numbers use the reserved `+1 415 555 01xx` range.
- Customer-facing wording describes the API as Twilio-compatible.
