# Distributed Video Processing & Streaming Platform
## Business Requirements Specification (BRS)

| Document field | Value |
| --- | --- |
| Document ID | BRS-VIDEO-001 |
| Version | 1.0 — Proposed baseline |
| Date | 2026-12-15 |
| Status | Draft for product and engineering review |
| Product type | Self-hostable video processing and streaming platform |
| Intended audience | Product owner, backend engineers, frontend engineers, platform engineers, QA |
| Scope | Video-on-demand (VOD), asynchronous processing, adaptive delivery, and an optional live-streaming extension |

> **Planning note:** This specification describes a proposed product rather than an existing service or a validated commercial opportunity. Capacity targets, retention periods, limits, and service-level objectives are provisional. They must be validated by load testing and infrastructure budgeting before production launch.

## 1. Executive summary

The product shall enable creators and application operators to upload video, process it asynchronously into multiple playback-ready renditions, and deliver it to viewers through a reliable web player. It shall support direct video hosting and an API-first integration model.

Unlike a conventional social video-sharing website, the platform shall focus on the video lifecycle: ingestion, validation, durable scheduling, distributed transcoding, packaging, publishing, playback, and deletion. Its core value is removing the need for customers to operate their own video-processing pipeline.

Processing shall remain reliable when individual workers fail, storage is temporarily unavailable, or workload demand exceeds available computing capacity. Users shall be able to track progress, cancel unfinished work, retry recoverable failures, and retrieve playback information.

Live streaming is a distinct second-stage capability with separate latency, capacity, and recovery requirements. It shall not be treated as a prerequisite for the initial VOD release.

## 2. Business context

### 2.1 Problem statement

Raw uploaded video is not necessarily suitable for internet playback. It may be too large, use an incompatible codec, have variable frame rates, or exceed the bandwidth and device capabilities of viewers. Uploads may be interrupted; processing may consume significant CPU and memory; failures may occur after partial output has already been produced.

A simple synchronous upload-and-convert service does not adequately address these conditions. It may block requests for extended periods, lose work during restarts, exhaust resources, or produce inconsistent results when several workers process the same asset.

### 2.2 Proposed solution

Provide a controlled service that accepts media asynchronously, manages the complete processing lifecycle, and exposes playback-ready output through stable interfaces.

The service shall:

- Support resumable uploads of large media files.
- Determine valid output renditions from the source media.
- Schedule and execute processing jobs across independent workers.
- Report processing status and retain useful operational diagnostics.
- Generate adaptive streaming manifests and media segments.
- Allow owners to publish, restrict access to, unpublish, or delete assets.
- Continue operating under bounded workload and infrastructure failures.
- Provide APIs suitable for integration into other applications.
- Extend to real-time broadcasts after the VOD pipeline is established.

### 2.3 Target users

| Stakeholder | Needs |
| --- | --- |
| Content owner | Upload, process, publish, manage, and delete videos without operating encoding infrastructure. |
| Application developer | Integrate uploads, processing status, playback URLs, and notifications via a documented API. |
| Viewer | Play video reliably across different devices and network conditions. |
| Platform operator | Control workload, monitor system health, diagnose failures, and manage capacity. |
| Trust and safety administrator | Restrict access, remove unauthorized content, and investigate reports when public hosting is enabled. |

### 2.4 Product positioning

The initial product is an infrastructure-oriented video platform, not a social network. The value proposition is predictable processing and reliable delivery rather than content discovery, audience growth, recommendations, or advertising.

## 3. Business objectives and success criteria

| ID | Objective | Proposed measurement |
| --- | --- | --- |
| BO-01 | Simplify video publication | A user can upload, process, and publish a supported video without manual intervention. |
| BO-02 | Improve playback compatibility | Published HLS assets play across the supported browser and device matrix. |
| BO-03 | Preserve accepted work | An acknowledged job survives an API or worker restart without requiring a new upload. |
| BO-04 | Handle load predictably | Processing concurrency remains bounded, and excess workload is queued or explicitly rejected. |
| BO-05 | Improve operational visibility | Operators can identify queue backlog, processing failures, and resource saturation. |
| BO-06 | Reduce bandwidth waste | Eligible assets provide multiple renditions and do not generate unnecessarily upscaled output. |
| BO-07 | Support external integration | A client can complete the VOD lifecycle through versioned APIs without relying on the dashboard. |
| BO-08 | Extend to real-time video | A later release supports live ingest, adaptive delivery, and optional recordings. |

### 3.1 Proposed pilot service objectives

These are engineering planning targets, not contractual SLAs. Establish a representative dataset and hardware profile before evaluating them.

| Metric | Proposed target | Measurement conditions |
| --- | --- | --- |
| API availability | 99.5% per calendar month | Successful synthetic checks of critical authenticated control-plane endpoints; maintenance handling defined before launch. |
| API latency | p95 ≤ 300 ms | Metadata and job-status reads at declared pilot load; excludes media transfer and transcoding. |
| Durable acceptance | 100% of acknowledged jobs recoverable in the failure test suite | Acknowledgement after durable state is recorded; tests cover process termination and restart, not arbitrary simultaneous storage destruction. |
| Supported-media completion | ≥ 99% | Valid test assets under normal operating conditions, with retries; excludes cancellation and explicitly unsupported media. |
| Processing start | 95% within 2 minutes | Measured only while the admitted pilot workload remains within declared capacity; queue saturation measured separately. |
| Playback startup | p95 ≤ 5 seconds | Supported clients, controlled network profile, published VOD asset, and specified cache state. |
| Cleanup | Within 24 hours after the configured retention or deletion deadline | Excludes documented legal holds and backup expiration windows. |

Transcoding duration shall be benchmarked as a function of source duration, resolution, codec, output ladder, and compute profile rather than promised as a fixed wall-clock SLA.

## 4. Scope and release boundaries

### 4.1 R1 — Core VOD platform (required)

- Account authentication and owner-scoped access.
- Upload sessions and resumable multipart ingestion.
- Media inspection and validation.
- Durable asynchronous processing jobs.
- Configurable worker concurrency, job leasing, retry, and recovery.
- Multi-resolution encoding and HLS packaging.
- Thumbnails and technical metadata.
- Processing status, cancellation, and controlled retry.
- Asset management and publication.
- Public and restricted playback.
- API access, basic dashboard, logs, metrics, and operational tools.
- Lifecycle cleanup and reconciliation of database/storage state.

### 4.2 R2 — Production-oriented VOD improvements

- Tenant quotas and configurable scheduling priorities.
- Signed webhook delivery with retries.
- Improved bitrate ladder selection and optional codecs.
- CDN integration, playback analytics, and retention policies.
- Worker autoscaling, disaster recovery exercises, and improved isolation.
- Moderation and reporting if publicly accessible user publishing is enabled.

### 4.3 R3 — Live streaming extension

- Stream creation and secure ingest credentials.
- Live ingest over a supported protocol such as RTMP or SRT.
- Real-time transcoding and adaptive playback.
- Live session health, reconnect behavior, and optional recording.
- Independent live and VOD capacity management.

### 4.4 Out of scope

- Social feeds, comments, subscriptions to creators, likes, and recommendation algorithms.
- Advertising insertion, creator payouts, billing, or monetization.
- Adult-content-specific workflows or a public, unrestricted content marketplace.
- Native mobile applications.
- Full nonlinear video editing or collaborative editing.
- Copyright identification at commercial-platform scale.
- DRM and studio-grade content protection.
- Interactive video conferencing.
- Multi-region active-active operation in the initial release.

## 5. Terminology and logical entities

| Term | Definition |
| --- | --- |
| Asset | An owner-scoped video resource with an independent identity and lifecycle. |
| Upload session | A temporary resource tracking multipart upload progress and expiration. |
| Source | The original uploaded media object, protected from unauthorized access. |
| Rendition | A processed version of the source at a defined resolution, bitrate, and codec profile. |
| Encoding profile | A versioned configuration defining eligible output renditions and packaging rules. |
| Job | A durable unit of requested processing. |
| Task | An independently retryable stage or rendition within a job. |
| Attempt | A single execution of a task by a worker. |
| Lease | Time-bounded ownership of an execution attempt, renewable while the worker is healthy. |
| Manifest | A playback description referencing media playlists and/or media segments. |
| Publication | A consistent, authorized set of playback outputs exposed to viewers. |
| Live session | A time-bounded ingestion and delivery session associated with a stream configuration. |
| Tenant | A logical owner or organization within which assets, quota usage, and permissions are scoped. |

## 6. End-to-end user journeys

### 6.1 Upload and publish

1. Owner signs in and creates an upload session for a new asset.
2. Client uploads chunks directly or through an authorized ingest interface.
3. Client finalizes the upload; the platform validates completeness and records the source.
4. The platform accepts a durable processing job and returns its identifier.
5. Workers inspect the source, determine eligible renditions, encode outputs, generate thumbnails, and package playback media.
6. The platform verifies that required outputs are complete and mutually consistent.
7. The asset becomes READY; the owner reviews the preview and chooses access visibility.
8. Publication exposes a playback reference; viewers access the player according to its visibility policy.

### 6.2 Interrupted upload

1. A client uploads part of a file and loses its connection.
2. The existing authorized session remains available within its retention window.
3. The client queries completed parts and uploads missing parts only.
4. The server finalizes the object only once all required parts are available and validated.
5. An expired or explicitly aborted session cannot publish an incomplete source.

### 6.3 Worker failure and retry

1. A worker leases a task and periodically renews its lease.
2. Worker failure prevents further renewal.
3. After lease expiration, a recovery mechanism makes the unfinished task eligible for retry.
4. A new attempt completes missing work; previous verified outputs may be reused.
5. Stale attempts cannot overwrite the authoritative result or publish the asset.
6. Terminal failures are recorded with a user-safe reason and an operator diagnostic.

### 6.4 Delete an asset

1. Owner requests deletion.
2. The platform blocks further publication and prevents new authorized playback sessions according to visibility policy.
3. Queued processing is canceled and running work is stopped or fenced from publication.
4. Cleanup removes source and generated objects according to retention and cache rules.
5. Reconciliation detects and retries failed cleanup until complete.

## 7. Functional business requirements

Priority legend: **M** — mandatory for the indicated release; **S** — should have; **C** — could have. Every requirement uses a stable identifier. Detailed technical design and API contracts will be separate deliverables.

### 7.1 Identity, tenancy, and access

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| IAM-01 | M | R1 | The platform shall authenticate asset owners and API clients. |
| IAM-02 | M | R1 | Every asset, upload session, job, and private playback resource shall be associated with a tenant or owner. |
| IAM-03 | M | R1 | Users shall not be able to inspect, mutate, or delete another tenant's protected resources by guessing identifiers. |
| IAM-04 | M | R1 | Operators shall have distinct administrative permissions for diagnostic and corrective actions. |
| IAM-05 | M | R1 | Credentials and playback permissions shall be revocable; secrets shall not appear in logs or URLs unless a deliberately scoped, expiring playback credential is required. |
| IAM-06 | S | R2 | Organizations shall be able to grant separate owner, editor, developer, and viewer roles. |

### 7.2 Media ingestion

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| ING-01 | M | R1 | The platform shall create an upload session and allocate a unique source location. |
| ING-02 | M | R1 | Uploads shall support resumability without requiring retransmission of previously verified parts. |
| ING-03 | M | R1 | Completion shall verify expected part information, total size, and supported integrity checks before processing is accepted. |
| ING-04 | M | R1 | The platform shall enforce configurable file-size, duration, and media-dimension limits. |
| ING-05 | M | R1 | Media inspection shall determine actual container, codecs, dimensions, duration, audio tracks, and relevant rotation or aspect-ratio information. |
| ING-06 | M | R1 | Unsupported, malformed, or disallowed inputs shall fail with a meaningful error without creating publishable output. |
| ING-07 | M | R1 | Repeated finalization for the same completed session shall not create duplicate assets or processing jobs. |
| ING-08 | M | R1 | Aborted and expired upload sessions shall be cleaned up without affecting finalized sources. |
| ING-09 | S | R2 | The platform shall support configurable tenant upload quotas and concurrent-session limits. |
| ING-10 | C | R2 | Authorized remote media ingestion may be supported under a separate network-access and security policy. |

### 7.3 Job management and processing orchestration

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| JOB-01 | M | R1 | Long-running processing shall occur asynchronously and shall not hold the initiating HTTP request open. |
| JOB-02 | M | R1 | Acknowledged jobs shall be stored durably and remain discoverable after service restart. |
| JOB-03 | M | R1 | Jobs shall be decomposable into independently identifiable tasks with explicit prerequisites. |
| JOB-04 | M | R1 | Independent workers shall be able to obtain eligible work without requiring a single in-memory scheduler. |
| JOB-05 | M | R1 | A task shall have at most one authoritative current execution owner; overlapping attempts shall not cause duplicate publication. |
| JOB-06 | M | R1 | The platform shall detect abandoned execution attempts and make recoverable work eligible again. |
| JOB-07 | M | R1 | Transient failures shall be retried with configurable attempt limits and delay; permanent failures shall not be retried indefinitely. |
| JOB-08 | M | R1 | Retried work shall avoid recomputing verified compatible outputs where practical. |
| JOB-09 | M | R1 | Processing concurrency shall be bounded by worker capacity and resource classes. |
| JOB-10 | M | R1 | Operators shall be able to inspect job and task states, attempts, and failure reasons. |
| JOB-11 | M | R1 | Authorized owners shall be able to cancel unfinished jobs; cancellation shall prevent subsequent publication. |
| JOB-12 | M | R1 | Authorized retry operations shall establish a new processing attempt without corrupting an existing published asset. |
| JOB-13 | S | R2 | Scheduling shall support tenant fairness, priorities, and admission control to prevent one tenant monopolizing resources. |
| JOB-14 | M | R1 | System restart and duplicate delivery shall not create duplicate authoritative business effects. |
| JOB-15 | M | R1 | Worker graceful shutdown shall either complete accepted tasks safely or leave them recoverable. |

### 7.4 Video transcoding and packaging

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| VID-01 | M | R1 | The platform shall generate playback renditions according to a versioned encoding profile. |
| VID-02 | M | R1 | Output ladders shall omit renditions above the source's effective resolution unless explicitly permitted by a profile. |
| VID-03 | M | R1 | The initial compatibility profile shall support H.264 video and AAC audio where an audio stream exists. |
| VID-04 | M | R1 | The platform shall preserve the intended display aspect ratio and orientation without stretching. |
| VID-05 | M | R1 | The platform shall support audio-less video, variable frame rate input, and common valid rotation metadata. |
| VID-06 | M | R1 | The platform shall package eligible renditions into HLS playlists and media segments with compatible switching boundaries. |
| VID-07 | M | R1 | The master playlist shall accurately describe available verified renditions and their playback attributes. |
| VID-08 | M | R1 | The platform shall generate at least one representative thumbnail and retain source and output technical metadata. |
| VID-09 | M | R1 | Outputs shall be staged privately until verification confirms the required publication set is complete. |
| VID-10 | M | R1 | Failed or canceled attempts shall not expose incomplete playlists or segments. |
| VID-11 | S | R2 | Owners shall be able to request supported profile variants or reprocessing while preserving an existing valid publication until replacement is ready. |
| VID-12 | C | R2 | Optional additional codecs, subtitle tracks, sprite previews, and content-aware encoding may be supported. |

### 7.5 Proposed initial encoding ladder

The following values are configurable starting points; actual settings must be validated for visual quality, source characteristics, and client compatibility. Resolutions represent maximum landscape frame dimensions; portrait media shall use equivalent orientation-aware bounds. Audio bitrate applies only when audio is present.

| Quality | Maximum frame size | Indicative video bitrate | Audio bitrate |
| --- | --- | --- | --- |
| 360p | 640 × 360 | 800 kbps | 96 kbps |
| 480p | 854 × 480 | 1.4 Mbps | 128 kbps |
| 720p | 1280 × 720 | 2.8 Mbps | 128 kbps |
| 1080p | 1920 × 1080 | 5 Mbps | 128 kbps |
| 1440p | 2560 × 1440 | 8 Mbps | 160 kbps |
| 2160p | 3840 × 2160 | 15 Mbps | 192 kbps |

- The source dimensions, orientation, and profile determine which renditions are eligible; very small sources may require a source-bounded rendition below the default ladder.
- The initial profile may cap output at 1080p to control resource usage; 1440p and 2160p are optional configurable extensions.
- Nominal bitrate values are not guarantees of quality or exact file size.
- An initial HLS segment target of approximately 4–6 seconds shall be validated against player compatibility, alignment, startup latency, and storage overhead.

### 7.6 Asset management and publishing

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| AST-01 | M | R1 | Owners shall list and view their assets, including metadata and lifecycle state. |
| AST-02 | M | R1 | Owners shall change supported descriptive metadata without forcing retranscoding. |
| AST-03 | M | R1 | Publication shall require a verified READY processing result. |
| AST-04 | M | R1 | Assets shall support public and restricted visibility; default visibility shall be restricted. |
| AST-05 | M | R1 | Unpublishing shall prevent new authorized playback access without necessarily deleting media. |
| AST-06 | M | R1 | Deletion shall be asynchronous when necessary, idempotent, and observable through a deletion status. |
| AST-07 | M | R1 | Retention and cleanup shall prevent indefinite accumulation of abandoned sources, failed attempts, and expired outputs. |
| AST-08 | S | R2 | Asset versions shall support an atomic switch to a new verified publication. |

### 7.7 Playback and distribution

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| PLB-01 | M | R1 | A published asset shall expose an authorized adaptive HLS playback reference. |
| PLB-02 | M | R1 | The web player shall play, pause, seek, control volume, and switch eligible quality levels automatically. |
| PLB-03 | M | R1 | Viewers shall be able to select an available rendition manually when supported by the player. |
| PLB-04 | M | R1 | Private playback authorization shall cover manifests and referenced media objects, not only the initial player page. |
| PLB-05 | M | R1 | Playback access shall distinguish unauthorized, unavailable, and unpublished content without leaking restricted metadata. |
| PLB-06 | M | R1 | The platform shall support concurrent playback without requiring transcoding per viewer. |
| PLB-07 | S | R2 | Published media shall be compatible with CDN delivery using coherent cache keys, versioning, and access policies. |
| PLB-08 | S | R2 | The platform shall collect aggregate playback startup, errors, buffering, and traffic metrics without unnecessary personal data. |

### 7.8 APIs, dashboard, and notifications

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| API-01 | M | R1 | The platform shall expose a versioned HTTP API for authentication, uploads, assets, jobs, publication, and deletion. |
| API-02 | M | R1 | API responses shall expose stable error codes, actionable validation errors, and request correlation identifiers. |
| API-03 | M | R1 | Mutating operations exposed to retrying clients shall provide explicit idempotency behavior where duplicate effects are possible. |
| API-04 | M | R1 | List operations shall support bounded pagination and owner scoping. |
| API-05 | M | R1 | Job status shall expose processing stage, verified progress where measurable, and terminal outcome. Progress must not falsely imply that completion is guaranteed. |
| API-06 | M | R1 | The dashboard shall offer upload, asset listing, processing status, preview, publication, and deletion. |
| API-07 | S | R2 | Status changes shall optionally be delivered in near real time to dashboard clients without relying on high-frequency polling. |
| API-08 | S | R2 | API clients shall be able to subscribe to signed processing and lifecycle webhook events. |
| API-09 | S | R2 | Webhooks shall use retryable, at-least-once delivery with unique event identifiers and a documented duplicate-handling contract. |

### 7.9 Live streaming extension

| ID | Priority | Release | Requirement |
| --- | --- | --- | --- |
| LIV-01 | M | R3 | Authorized owners shall create a live-stream configuration and obtain a rotatable ingest credential. |
| LIV-02 | M | R3 | The platform shall accept live input from at least one documented encoder protocol. |
| LIV-03 | M | R3 | Each accepted session shall have a unique identity, observable lifecycle, and bounded processing capacity. |
| LIV-04 | M | R3 | The platform shall transcode live input into eligible real-time renditions and deliver an adaptive stream. |
| LIV-05 | M | R3 | Viewers shall be able to join an active stream without waiting for stream completion. |
| LIV-06 | M | R3 | The platform shall detect stalled or disconnected input and expose the session's current health. |
| LIV-07 | M | R3 | A documented reconnect policy shall define when a stream resumes the existing session or begins a new session. |
| LIV-08 | M | R3 | Live and VOD workloads shall have independent capacity controls so a VOD backlog cannot starve an admitted live session. |
| LIV-09 | M | R3 | Owners and operators shall be able to end live sessions and revoke ingest access. |
| LIV-10 | S | R3 | Owners shall optionally record broadcasts and convert them into VOD assets. |
| LIV-11 | S | R3 | Operators shall monitor ingest bitrate, dropped frames, encoding throughput, segment freshness, and viewer delivery errors. |
| LIV-12 | C | R3 | Low-latency HLS or alternative low-latency delivery may be added after standard live HLS is validated. |

## 8. Lifecycle and business rules

### 8.1 Asset state model

```mermaid
stateDiagram-v2
    [*] --> UPLOADING
    UPLOADING --> VALIDATING: Upload finalized
    UPLOADING --> FAILED: Upload expired or rejected
    VALIDATING --> QUEUED: Source accepted
    VALIDATING --> FAILED: Invalid source
    QUEUED --> PROCESSING: First task starts
    PROCESSING --> QUEUED: Retry pending
    PROCESSING --> READY: Required outputs verified
    PROCESSING --> FAILED: Terminal failure
    QUEUED --> CANCELED: Owner cancels
    PROCESSING --> CANCELED: Owner cancels
    FAILED --> QUEUED: Authorized retry of valid source
    CANCELED --> QUEUED: Authorized restart of valid source
    UPLOADING --> DELETING: Delete
    VALIDATING --> DELETING: Delete
    QUEUED --> DELETING: Delete
    PROCESSING --> DELETING: Delete
    READY --> DELETING: Delete
    FAILED --> DELETING: Delete
    CANCELED --> DELETING: Delete
    DELETING --> DELETED: Cleanup complete
    DELETED --> [*]
```

Visibility/publication is a separate state from processing. A READY asset is not necessarily published. A published asset remains playable during replacement processing in R2 until its new version is verified, unless access is revoked.

### 8.2 Task state model

| State | Meaning |
| --- | --- |
| PENDING | Prerequisites may not yet be satisfied. |
| QUEUED | Eligible to be claimed by a worker. |
| RUNNING | An active attempt owns a valid execution lease. |
| RETRY_WAIT | A recoverable failure occurred; task awaits its next eligibility time. |
| SUCCEEDED | An authoritative verified result exists. |
| FAILED | A permanent error or exhausted retry budget prevents completion. |
| CANCELED | Task is no longer authorized to produce a business result. |

A task with an expired lease is recoverable, not automatically successful or permanently failed. Successful results may be reused only if input identity, encoding profile, output specification, and verification remain compatible.

### 8.3 Business rules

| ID | Rule |
| --- | --- |
| RULE-01 | The same asset identity shall not imply identical processing versions or attempts. |
| RULE-02 | No viewer may access staging outputs through the publication interface. |
| RULE-03 | Publication must refer to one coherent verified output version, not a mixture of attempts or profiles. |
| RULE-04 | Required renditions must all complete before READY; optional rendition failures may be recorded separately if policy permits publication. |
| RULE-05 | Invalid source files are permanent failures until replaced; transient infrastructure failures are potentially retryable. |
| RULE-06 | The platform does not assume exactly-once job execution. It requires idempotent, fenced authoritative results under duplicate execution. |
| RULE-07 | Cancellation is a durable intent. It must win over a later stale completion if cancellation was committed first. |
| RULE-08 | Deletion shall revoke publication before asynchronous physical cleanup; documented cache and token lifetimes govern already-issued access. |
| RULE-09 | Asset limits are enforced at a trusted server-side boundary, not solely in the browser. |
| RULE-10 | Processing progress is an estimate; terminal success is based on output verification. |
| RULE-11 | Quotas account for original media and generated outputs according to a documented accounting policy. |
| RULE-12 | Logs shall never contain video credentials, private signed URLs, or unnecessary content payloads. |
| RULE-13 | A user must be authorized to upload and publish the content. Public hosting is gated by an appropriate content policy and reporting process. |

## 9. Non-functional requirements

### 9.1 Performance and scalability

| ID | Requirement |
| --- | --- |
| NFR-P01 | Control-plane latency shall remain independent of transcoding duration. |
| NFR-P02 | Upload and playback shall stream data or use storage-native transfer rather than hold entire large media files in application memory. |
| NFR-P03 | Workers shall have explicit resource budgets, including concurrent processes, CPU, memory, temporary storage, and job time limits. |
| NFR-P04 | Additional compatible workers shall increase processing capacity where storage, networking, and scheduler throughput are not bottlenecks. |
| NFR-P05 | Backpressure shall protect the system under queue growth or capacity exhaustion; admissions may be limited with retry guidance. |
| NFR-P06 | Queue delay, processing duration, throughput, and resource saturation shall be measured independently. |
| NFR-P07 | Media delivery shall not require an API process to proxy bytes for every viewer when authorized direct delivery is available. |
| NFR-P08 | Live sessions shall have independent admission limits and real-time capacity requirements. |

### 9.2 Reliability and consistency

| ID | Requirement |
| --- | --- |
| NFR-R01 | Process crashes shall not lose durably accepted jobs or enable unauthorized state transitions. |
| NFR-R02 | Temporary dependency failures shall have bounded timeouts, controlled retries, and meaningful degraded behavior. |
| NFR-R03 | The platform shall reconcile inconsistent storage and database state caused by partial operations. |
| NFR-R04 | It shall detect and clean orphaned staging objects while preserving active and published versions. |
| NFR-R05 | Deployment and worker restart shall support graceful shutdown and work recovery. |
| NFR-R06 | Backup and recovery procedures shall define what metadata, configuration, and media are protected, with tested restoration. |
| NFR-R07 | A single-node development environment is acceptable for R1; high availability claims require a separately validated redundant deployment. |

### 9.3 Security and privacy

| ID | Requirement |
| --- | --- |
| NFR-S01 | Production traffic shall use TLS; storage, database, and service access shall follow least privilege. |
| NFR-S02 | Uploaded media shall be treated as untrusted input. Inspection and encoding processes shall be isolated from privileged host resources and subject to resource limits. |
| NFR-S03 | Object storage shall be private by default. Public or restricted delivery shall use explicit publication policies. |
| NFR-S04 | Authorization shall be checked for each protected object and operation; tenant isolation shall be covered by negative tests. |
| NFR-S05 | Public endpoints shall enforce abuse controls, request limits, and applicable tenant quotas. |
| NFR-S06 | Restricted playback credentials shall expire and be scoped to their intended asset or publication. |
| NFR-S07 | Administrative access and security-sensitive owner actions shall be auditable without recording secrets. |
| NFR-S08 | The platform shall define retention, deletion, dependency patching, secret rotation, and incident response procedures. |
| NFR-S09 | Publicly accessible user publishing shall not launch until applicable content-policy, rights, takedown, moderation, and privacy requirements are reviewed. Jurisdiction-specific obligations remain a separate legal assessment. |

### 9.4 Observability and operability

| ID | Requirement |
| --- | --- |
| NFR-O01 | Structured logs shall include request, asset, job, task, and attempt identifiers when applicable. |
| NFR-O02 | Metrics shall cover request rates, error rates, latency, queue depth and age, job outcomes, retries, processing throughput, worker health, and storage errors. |
| NFR-O03 | Distributed traces shall connect request acceptance, asynchronous dispatch, worker execution, and storage operations where practical. |
| NFR-O04 | Dashboards and alerts shall identify unhealthy workers, stale leases, exhausted retries, storage errors, and escalating queue delay. |
| NFR-O05 | Operational tools shall permit controlled job inspection, retry, and cancellation without manual database edits. |
| NFR-O06 | Operators shall be able to distinguish user input errors from platform failures and capacity saturation. |

### 9.5 Maintainability and compatibility

| ID | Requirement |
| --- | --- |
| NFR-M01 | Encoding configuration, job policy, limits, and dependency addresses shall be configurable without recompiling the platform where practical. |
| NFR-M02 | Database and API evolution shall use documented versioning and migration procedures. |
| NFR-M03 | Integration and failure-injection tests shall run against actual representative database and storage dependencies before release. |
| NFR-M04 | The initial compatibility matrix shall include current supported desktop browsers and selected mobile browsers, using native HLS or an appropriate HLS player implementation. |
| NFR-M05 | The project shall include a reproducible local development deployment and operator documentation. |

## 10. Capacity envelope and data lifecycle

### 10.1 Proposed initial defaults

These values are configurable pilot limits, not promises about available hardware.

| Parameter | Initial assumption |
| --- | --- |
| Source upload size | Up to 10 GB |
| Maximum source duration | 120 minutes |
| Maximum source resolution | Up to 2160p, with higher output renditions optional |
| Baseline output profile | 360p–1080p, source-bounded |
| Upload session lifetime | 24 hours |
| Automatic retry budget | Up to 3 attempts per retryable task |
| Initial worker concurrency | 1 encoding task per worker, configurable after profiling |
| Failed temporary output retention | 24 hours |
| Deletion cleanup target | Within 24 hours |
| Original source retention | Until asset deletion by default; configurable later |
| Control-plane backup target | Proposed daily backups; validate recovery objectives |

### 10.2 Capacity planning

A representative load test shall explicitly define:

- Number of simultaneous uploading clients and active viewers.
- File duration, source size, codec mix, resolution, frame rate, and output profiles.
- Worker instance specifications, available temporary disk, storage throughput, and network bandwidth.
- Arrival rate of jobs, average compute time, and backlog growth.
- Cache hit rate and playback egress.
- Limits for job admission and operational alerts.

A stable queue requires sustained admitted work to fit available effective processing capacity. Increasing workers is not sufficient when storage or network throughput is already saturated.

Illustrative storage estimate: a 10-minute asset with four video renditions at 0.8, 1.4, 2.8, and 5 Mbps generates approximately 750 MB of video payload in total, before audio, container/segment overhead, thumbnails, source storage, replication, and temporary copies. Actual output varies with encoder settings and content.

## 11. Proposed system context and implementation constraints

This section records a feasible reference implementation to help engineering begin. Alternatives remain valid if they satisfy the requirements above.

```mermaid
flowchart TD
    U[Owner / application client] --> A[Control-plane API]
    U -->|Authorized multipart upload| S[(Object storage)]
    A --> D[(Durable metadata and task store)]
    W[Processing worker fleet] -->|Claim and renew task leases| D
    W -->|Read source / write staged outputs| S
    W --> F[FFmpeg / media inspection]
    W -->|Commit verified result| D
    A -->|Publish verified version| D
    V[Viewer] --> P[Playback authorization / player]
    P --> A
    P -->|Authorized playback| C[Media delivery / CDN]
    C --> S
    R[Cleanup and reconciliation worker] --> D
    R --> S
```

### 11.1 Reference technology choices

| Capability | Candidate |
| --- | --- |
| Backend and workers | Go |
| Media processing | FFmpeg and FFprobe |
| Durable metadata and initial task queue | PostgreSQL |
| Media storage | S3-compatible object storage |
| Playback format | HLS |
| Web UI | TypeScript and an appropriate HLS player |
| Telemetry | OpenTelemetry instrumentation and collector as appropriate; separate metrics, traces, and log backends |
| Local deployment | Docker Compose |
| Live ingest | Dedicated RTMP or SRT-capable ingestion component |
| Optional later queue | A message broker if demonstrated throughput, delivery, or integration needs justify it |

PostgreSQL can serve as the initial durable task queue. Short transactions may atomically claim eligible work using row locks such as FOR UPDATE SKIP LOCKED; the transaction must conclude before a long encoding process begins. A persisted lease and attempt identifier, rather than a held database lock, protect long-running task ownership.

Storage operations and database updates do not share an atomic transaction. The design shall explicitly address staging, idempotent object operations, conditional state changes, reconciliation, and cleanup. Selecting a broker does not remove those requirements.

### 11.2 Conceptual API capabilities

The following illustrates the control-plane surface, not a finalized OpenAPI specification.

| Operation | Purpose |
| --- | --- |
| Create upload session | Start owner-scoped ingestion. |
| Get upload session | Recover progress and completed parts. |
| Authorize upload part | Grant bounded permission to transfer a part. |
| Finalize or abort upload | Accept a complete source or terminate an incomplete session. |
| List/get assets | Read owner-scoped media metadata. |
| Get job/task progress | Inspect processing state and user-safe failure details. |
| Cancel/retry processing | Control asynchronous work. |
| Publish/unpublish asset | Change controlled visibility. |
| Authorize playback | Obtain an appropriate public or restricted playback reference. |
| Delete asset | Start durable deletion and cleanup. |
| Manage live stream | R3: configure, rotate credentials, get session status, and end stream. |

## 12. Failure scenarios and expected business behavior

| Scenario | Required outcome |
| --- | --- |
| API terminates immediately after durable job acceptance | The client can recover the accepted asset/job using its identifier or idempotency key. |
| Client finalizes the same upload twice | No duplicate source registration or processing job. |
| Two workers claim concurrently | Claims are coordinated; only the authoritative attempt can commit its result. |
| Worker is killed mid-encoding | Lease expires, partial output remains unpublished, and recoverable work is retried. |
| Old worker resumes after losing its lease | It cannot promote obsolete output or mark the current attempt successful. |
| One rendition fails after other renditions succeed | Compatible verified results may be reused; required incomplete outputs prevent publication. |
| Object upload succeeds but database update fails | Reconciliation or safe retry resolves the mismatch without exposing orphan artifacts. |
| Database becomes temporarily unavailable | No false acknowledgement of unpersisted work; dependencies recover through bounded retries. |
| Storage becomes temporarily unavailable | Processing fails recoverably where possible; invalid manifests are not published. |
| Queue grows beyond admission capacity | Work is bounded; new callers receive explicit retry or quota feedback when necessary. |
| Owner cancels while a worker is finishing | Committed cancellation prevents stale publication. |
| Owner deletes while processing is active | Publication is disabled; active work is stopped or fenced; cleanup does not resurrect the asset. |
| Cleanup removes only some objects | Deletion remains recoverable and incomplete until remaining required objects are handled. |
| Another tenant guesses an asset or object ID | Access is denied without disclosure of protected content. |
| Viewer network bandwidth drops | Player can switch to a lower available rendition rather than rely on manual replacement of the source. |
| Live input disconnects (R3) | Session health changes, reconnect policy applies, and stale input is not reported as healthy. |

## 13. Acceptance criteria and verification plan

| Test | Requirement coverage | Acceptance condition |
| --- | --- | --- |
| AC-01 — Complete VOD lifecycle | ING, VID, AST, PLB | Upload a supported 1080p test clip, produce configured eligible renditions, publish it, and play/seek it in supported clients. |
| AC-02 — Resume transfer | ING-02, ING-03, ING-07 | Interrupt a multipart upload, resume only missing parts, finalize twice, and verify one accepted job and one source. |
| AC-03 — Reject bad input | ING-04–06, NFR-S02 | Reject oversized, disallowed, and corrupted fixtures without published output or unrecoverable worker resource exhaustion. |
| AC-04 — Source-bounded encoding | VID-02, VID-04, VID-05 | Test low-resolution, portrait, rotated, and silent fixtures; verify valid orientation and no unintended upscaling. |
| AC-05 — Worker recovery | JOB-02, JOB-05–08 | Terminate a worker during a task; verify recovery within the configured lease/retry policy and eventual authoritative result. |
| AC-06 — Stale attempt fencing | JOB-05, JOB-14, RULE-03 | Force lease expiry and a replacement attempt; confirm the original attempt cannot commit or overwrite the published result. |
| AC-07 — Partial rendition failure | VID-09–10, RULE-04 | Fail one required rendition; verify no partial publication and reuse of compatible verified outputs on retry. |
| AC-08 — Bounded concurrency | JOB-09, NFR-P03–05 | Submit workload beyond capacity, verify configured concurrency limits and explicit queueing/rejection without uncontrolled resource growth. |
| AC-09 — Cross-store inconsistency | NFR-R03–04 | Inject failure between object write and metadata commit; verify reconciliation avoids invalid publication and cleans orphan output. |
| AC-10 — Cancellation and deletion | JOB-11, AST-06–07 | Cancel/delete during execution; verify no later publication, idempotent retries, and completed cleanup within the documented target. |
| AC-11 — Access control | IAM-02–05, PLB-04–05 | Attempt cross-tenant API access and direct private manifest/segment access; verify unauthorized requests fail. |
| AC-12 — Adaptive playback | VID-06–07, PLB-02–03 | Apply a controlled bandwidth reduction; observe switching among valid renditions and confirm manual quality selection where supported. |
| AC-13 — Operational visibility | NFR-O01–06 | Trace an accepted asset through its worker tasks, observe a failure, and identify it via metrics and logs without exposing credentials. |
| AC-14 — Performance objectives | Section 3.1, NFR-P01–08 | Execute the declared pilot load profile and report latency, queueing, resource use, completion, and playback startup. |
| AC-15 — Recovery documentation | NFR-R05–07 | Restart the environment and execute a documented backup/restore drill against the declared recovery scope. |
| AC-16 — Webhook delivery (R2) | API-08–09 | Simulate endpoint timeout and duplicate delivery; verify signed retries and stable event identity. |
| AC-17 — Live session (R3) | LIV-01–09 | Ingest a test stream, play adaptive live output, disconnect/reconnect, and verify session state and capacity isolation. |
| AC-18 — Recorded live stream (R3, optional) | LIV-10 | End a recorded broadcast and verify its recording enters the normal VOD lifecycle. |

Release acceptance requires all mandatory requirements for that release to pass or have a documented, approved exception. Optional features shall not silently become release blockers.

## 14. Delivery plan

The following are implementation milestones rather than fixed dates. For a solo engineering project, R1 should be built incrementally; R2 and R3 may take substantially longer and should not be required for an initial demo.

| Milestone | Deliverable | Exit condition |
| --- | --- | --- |
| M1 — Vertical slice | Upload a small source, encode one rendition, play it | End-to-end pipeline works with reproducible local setup. |
| M2 — Durable orchestration | Durable jobs, worker claiming, retries, leases, fencing | AC-05 and AC-06 pass with multiple worker instances. |
| M3 — Media processing | Media validation, ladder, manifests, thumbnails | AC-01, AC-03, AC-04, and AC-07 pass. |
| M4 — Reliable ingestion and lifecycle | Resumable upload, cancellation, deletion, reconciliation | AC-02, AC-09, and AC-10 pass. |
| M5 — Product usability and security | Owner controls, dashboard, access policy, player | AC-11 and AC-12 pass; documented integration API. |
| M6 — Pilot hardening | Observability, load tests, backup/restore, runbooks | AC-08, AC-13–15 pass and R1 release review is complete. |
| M7 — Production VOD extension | Priorities, quotas, delivery integration, webhooks | Applicable R2 acceptance criteria pass. |
| M8 — Live streaming | Ingest, real-time processing, reconnect, live delivery | Applicable R3 acceptance criteria pass under a separate live capacity profile. |

## 15. Risks, dependencies, and assumptions

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Encoding exhausts CPU or memory | API instability, host failure, slow backlog recovery | Separate worker resources, bounded concurrency, process isolation, realistic benchmarks. |
| Storage and egress become expensive | Unsustainable operating costs | Configurable ladders and retention, quotas, usage accounting, cache hit monitoring. |
| Cross-store operations partially fail | Orphan objects or inconsistent state | Staging, fenced commits, idempotency, reconciliation, and failure testing. |
| Untrusted media exploits or stalls processing tools | Security exposure or resource exhaustion | Isolation, dependency patching, restricted privileges, resource and time limits. |
| Invalid media packaging | Playback errors or failed quality switching | Automated manifest/segment validation and compatibility testing. |
| Large backlog causes poor user experience | Delayed processing | Admission control, queue-age monitoring, transparent job status, worker capacity planning. |
| Live streaming complexity delays VOD | Scope creep and unfinished initial release | Independent R3 release gate. |
| Unrestricted public publishing enables abuse | Legal, operational, and user-safety exposure | Restricted defaults; content policy, rights verification where appropriate, reporting and moderation before public launch. |
| Overengineering premature infrastructure | Slow development and more failure modes | Start with durable PostgreSQL coordination and object storage; introduce additional services only for demonstrated needs. |

### Assumptions

- The initial environment is self-hosted or developer-controlled and not a globally available commercial service.
- Users own or have authorization to process and publish their media.
- Open-source media tools and compatible storage are available and properly licensed for the intended deployment.
- Infrastructure costs, client demand, and geographic distribution have not been validated.
- R1 supports a limited codec and browser matrix rather than arbitrary media.
- Sample operation targets assume a documented pilot hardware profile and a bounded admitted workload.
- Legal and privacy obligations depend on hosting model, audience, and jurisdiction and require separate review before public launch.

## 16. Open decisions before implementation

| ID | Decision | Proposed initial direction |
| --- | --- | --- |
| DEC-01 | Product name and intended users | API-first video infrastructure with a simple owner dashboard. |
| DEC-02 | Authentication model | Owner-scoped accounts first; service API credentials as a required integration path. |
| DEC-03 | Encoding ladder and maximum output | 360p–1080p baseline; enable higher renditions after profiling. |
| DEC-04 | Required source fixtures and codec matrix | Define a small representative test corpus and document rejections. |
| DEC-05 | Queue implementation | PostgreSQL-based durable scheduling first; evaluate a broker later if justified. |
| DEC-06 | Storage vendor and transfer method | S3-compatible storage with scoped multipart upload capability. |
| DEC-07 | Restricted playback authorization | Time-bounded asset-scoped access; decide CDN/token implementation in technical design. |
| DEC-08 | Retention, deletion, and backup windows | Configurable policy with explicit cache/token and backup-expiration semantics. |
| DEC-09 | Pilot traffic and worker budget | Determine after benchmark and infrastructure-cost assessment. |
| DEC-10 | Live ingest protocol and latency | Select after VOD acceptance; standard HLS before low-latency delivery. |
| DEC-11 | Public user publishing | Disabled or tightly controlled until operational and policy readiness is approved. |
| DEC-12 | Source and publication versioning policy | Keep an original source and immutable verified publication outputs; detail reprocessing in R2 design. |

## 17. Definition of done — R1

R1 is complete when an authenticated owner can resumably upload a supported video, receive a durable job identifier, observe its processing, and publish an authorized HLS asset without manual database or storage manipulation.

The platform must also demonstrate that:

- Independent workers can distribute processing under a defined resource budget.
- An interrupted worker can lose its lease and be replaced without invalid completion.
- Duplicate requests and duplicate executions do not produce duplicate authoritative outcomes.
- Partial storage/database failures are detected and reconciled.
- Restricted media is inaccessible to unauthorized viewers.
- Cancellation and deletion prevent later publication by stale attempts.
- Queue behavior, failures, and processing performance are observable.
- The local environment, API usage, capacity assumptions, known limitations, and recovery procedures are documented.

---

**End of specification.** Technical design deliverables to follow: architecture decision records, database schema, API specification, detailed task state machine and fencing protocol, encoding profiles, security threat model, deployment topology, load-test plan, and operational runbooks.
