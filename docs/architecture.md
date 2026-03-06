# Hashigo — System Architecture

> **Module**: `github.com/abhipray-cpu/hashigo` | **Language**: Go 1.21+ | **Pattern**: Hexagonal / Ports-and-Adapters

---

## Table of Contents

1. [C1 — System Context](#c1--system-context)
2. [C2 — Container Diagram](#c2--container-diagram)
3. [C3 — Component Diagram](#c3--component-diagram)
4. [Operational Flow](#operational-flow)
5. [Sequence Diagram — Async Send Flow](#sequence-diagram--async-send-flow)
6. [Sequence Diagram — DLQ Retry Flow](#sequence-diagram--dlq-retry-flow)
7. [Concurrency Model](#concurrency-model)
8. [Resilience Architecture](#resilience-architecture)
9. [Package Map](#package-map)

---

## C1 — System Context

The outermost view: who uses Hashigo and which external systems it connects to.

```mermaid
flowchart TD
    classDef person fill:#08427B,color:#fff,stroke:#073B6F
    classDef system fill:#1168BD,color:#fff,stroke:#0E5AA7
    classDef ext fill:#999999,color:#fff,stroke:#6B6B6B

    DEV["Developer / Application\nGo service that imports hashigo"]:::person
    HASHIGO["Hashigo\nMulti-channel Notification Library\nEmbeddable Go module"]:::system
    EMAIL_SVC["Email Services\nSendGrid · SES · SMTP"]:::ext
    SMS_SVC["SMS Services\nTwilio · Vonage · Plivo"]:::ext
    PUSH_SVC["Push Services\nFCM · APNs"]:::ext
    VOICE_SVC["Voice Services\nTwilio Voice · Vonage Voice"]:::ext
    CHAT_SVC["Chat Platforms\nSlack · Telegram · Discord\nTeams · WhatsApp"]:::ext
    INAPP_SVC["In-App / Real-Time\nAbly · Pusher · WebSocket"]:::ext
    WEBHOOK_SVC["Webhook Endpoints\nHTTP POST · Signed HTTP POST"]:::ext
    REDIS["Redis\nOptional backing store\nQueue · DLQ · CB · RateLimiter"]:::ext

    DEV -->|"Send / SendSync / SendBatch\nGetStatus / Cancel / Retry / Close"| HASHIGO
    HASHIGO -->|"HTTPS / SMTP"| EMAIL_SVC
    HASHIGO -->|"HTTPS"| SMS_SVC
    HASHIGO -->|"HTTPS / HTTP2"| PUSH_SVC
    HASHIGO -->|"HTTPS"| VOICE_SVC
    HASHIGO -->|"HTTPS / WSS"| CHAT_SVC
    HASHIGO -->|"HTTPS / WSS"| INAPP_SVC
    HASHIGO -->|"HTTP POST"| WEBHOOK_SVC
    HASHIGO -.->|"TCP 6379 (optional)"| REDIS
```

| Concern | Detail |
|---|---|
| Embedding model | Hashigo is a Go library — no separate process, no sidecar |
| 11 notification channels | Email, SMS, Push, Voice, InApp, WhatsApp, Telegram, Slack, Teams, Discord, Webhook |
| Redis is optional | All adapters fall back to in-process memory implementations |
| Single public API | 7 methods: `Send`, `SendSync`, `SendBatch`, `GetStatus`, `Cancel`, `Retry`, `Close` |

---

## C2 — Container Diagram

The major logical containers (packages) inside the library and how they relate.

```mermaid
flowchart LR
    classDef api    fill:#2D882D,color:#fff,stroke:#226622
    classDef domain fill:#4B0082,color:#fff,stroke:#3A0066
    classDef port   fill:#7B3F00,color:#fff,stroke:#5C2F00
    classDef core   fill:#1168BD,color:#fff,stroke:#0E5AA7
    classDef adapt  fill:#AA3939,color:#fff,stroke:#882E2E
    classDef ext    fill:#999999,color:#fff,stroke:#6B6B6B

    subgraph PUB["Public API — pkg/hashigo"]
        direction TB
        H["Hashigo\nNew · Send · SendSync\nSendBatch · GetStatus\nCancel · Retry · Close"]:::api
        OPT["Options / Config\nWithQueue · WithProvider\nWithPipeline · WithDLQ\nWithWorkerCounts · WithDLQRetry"]:::api
    end

    subgraph DOM["Domain Model — pkg/domain"]
        direction TB
        NOTIF["Notification\nID · Recipient · Body · Channel\nPriority · Status · Metadata\nExpiresAt · NotBefore · DLQRetryCount"]:::domain
        ENUMS["Channel (11) · Priority (3)\nStatus (5) · PushPlatform"]:::domain
    end

    subgraph PORTS["Port Interfaces — pkg/ports"]
        direction TB
        INB["inbound\nNotificationService\nBatchProcessor · DLQManager"]:::port
        OUTB["outbound\nQueue · ScopedQueue · Provider\nDLQ · CircuitBreaker · RateLimiter\nRetryManager · Pipeline · Router\nLogger · Metrics"]:::port
    end

    subgraph CORE["Core Engine — internal/core"]
        direction TB
        BOOT["Bootstrap\nSingle wiring point\nBuild(Params) → Result"]:::core
        SVC["NotificationService\nOrchestrates admission\nrouting and queuing\nStatus + Cancel tracking"]:::core
        ADM["Admission Pipeline\nIdempotency → Sanitizer\nEnricher → Validator"]:::core
        RTR["Router\nRegistry + HealthChecker\nHealthy → Degraded → skip"]:::core
        WRK["Workers\nDispatcher · Pool · Worker\nDLQ Retry Worker"]:::core
        RET["Retry Manager\nBackoff · Classifier\nDLQ integration"]:::core
    end

    subgraph ADAPT["Adapters — internal/adapters"]
        direction TB
        QA["Queue\nMemory (ring buffer)\nRedis (BRPOP + ScopedQueue)"]:::adapt
        DA["DLQ\nMemory · Redis"]:::adapt
        RA["Resilience\nCircuitBreaker: local · redis\nRateLimiter: local · redis"]:::adapt
        OA["Observability\nLogger: stdout · structured\nMetrics: log · prometheus"]:::adapt
        PA["25 Provider Adapters\nEmail · SMS · Push · Voice\nSlack · Telegram · Discord\nTeams · WhatsApp · InApp\nWebhook"]:::adapt
    end

    EXT["External Services\nEmail · SMS · Push · Voice\nChat · InApp · Webhook · Redis"]:::ext

    H --> BOOT
    BOOT --> SVC
    SVC --> ADM
    SVC --> RTR
    SVC --> QA
    BOOT --> WRK
    WRK --> PA
    WRK --> RA
    WRK --> DA
    PA --> EXT
    QA -.-> EXT
    DA -.-> EXT
    RA -.-> EXT
```

| Container | Package | Responsibility |
|---|---|---|
| Public API | `pkg/hashigo` | User-facing facade; wires options into bootstrap |
| Domain Model | `pkg/domain` | Pure value types — no dependencies |
| Port Interfaces | `pkg/ports` | Contracts between core and adapters (hexagonal boundary) |
| Core Engine | `internal/core` | Business logic — admission, routing, dispatching, retry |
| Adapters | `internal/adapters` | Infrastructure implementations of port interfaces |

---

## C3 — Component Diagram

The internal components of the core engine and their interactions.

```mermaid
flowchart TD
    classDef entry  fill:#2D882D,color:#fff,stroke:#226622
    classDef stage  fill:#E8A317,color:#000,stroke:#C68E17
    classDef engine fill:#1168BD,color:#fff,stroke:#0E5AA7
    classDef worker fill:#AA3939,color:#fff,stroke:#882E2E
    classDef infra  fill:#555555,color:#fff,stroke:#333333
    classDef store  fill:#4B0082,color:#fff,stroke:#3A0066

    CALLER(["Caller\nhashigo.Send(ctx, notif)"]):::entry

    subgraph ADMISSION["Admission Pipeline — internal/core/admission"]
        direction LR
        S1["Idempotency\nReject duplicate key\nwithin 24h TTL\n500K entry cap"]:::stage
        S2["Sanitizer\nStrip script · style\niframe · on-event attrs\nNormalize whitespace"]:::stage
        S3["Enricher\nAssign ULID\nDefault Priority · Status\nCreatedAt · UpdatedAt\nMaxRetries default"]:::stage
        S4["Validator\nChannel-specific rules\nEmail: To + Body\nSMS: PhoneNumber\nPush: DeviceToken\n+8 more channels"]:::stage
        S1 --> S2 --> S3 --> S4
    end

    subgraph SERVICE["NotificationService — internal/core/service"]
        direction TB
        SEND["Send\n1. Guard: closed / ctx / nil / expired\n2. Run admission pipeline\n3. Route to provider\n4. Clone notification\n5. EnqueueScoped(provider, priority)\n6. Return notificationID"]:::engine
        BATCH["SendBatch\nFan-out to Send\nTrack via batchID"]:::engine
        SYNC["SendSync\nPipeline then Route\nthen Provider.Send directly\nNo queue — no retry"]:::engine
        STAT["GetStatus / Cancel / Retry\nIn-memory status map\n100K max with LRU eviction\nCancel set checked by workers"]:::engine
    end

    subgraph ROUTING["Router — internal/core/router"]
        direction TB
        REG["Registry\nChannel → Provider list\nMultiple providers per channel\nThread-safe RWMutex"]:::engine
        HC["HealthChecker\nPer-provider counters\nDegraded at 3 consecutive fails\nUnhealthy at 5 consecutive fails\nAuto-recover on success"]:::engine
        ROUTE["Router.RouteWithContext\n1. Get providers for channel\n2. Classify by health state\n3. Select Healthy first\n4. Fallback to Degraded\n5. Skip Unhealthy\n6. Push: platform routing\n7. Error if all unhealthy"]:::engine
        REG --> ROUTE
        HC --> ROUTE
    end

    QUEUE[("Priority Queue\nHigh · Medium · Low lanes\nMemory: ring buffer 1M cap\nRedis: BRPOP blocking dequeue\nScopedQueue: partitioned\nby provider name")]:::store

    subgraph DISPATCH["Dispatcher + Workers — internal/core/worker"]
        direction TB
        DISP["Dispatcher\n1 per (channel, provider)\nCreates 3 priority pools\nManages lifecycle"]:::worker
        subgraph POOLS["Worker Pools"]
            direction LR
            PH["High Pool\n10 goroutines default"]:::worker
            PM["Medium Pool\n5 goroutines default"]:::worker
            PL["Low Pool\n2 goroutines default"]:::worker
        end
        WLOOP["Worker Loop\n1. DequeueScopedBlocking\n2. IsCancelled check\n3. NotBefore deferral\n4. IsExpired check\n5. RateLimiter.Wait\n6. CircuitBreaker.Call\n7. Provider.Send\n8. RecordSuccess/Failure\n9. RetryManager.ShouldRetry\n10. Re-enqueue or DLQ.Add"]:::worker
        DISP --> POOLS
        PH --> WLOOP
        PM --> WLOOP
        PL --> WLOOP
    end

    subgraph RESILIENCE["Resilience"]
        direction LR
        RL["RateLimiter\nPer-provider key\nToken bucket\nLocal or Redis"]:::infra
        CB["CircuitBreaker\nPer-provider name\nClosed · Open · HalfOpen\nLocal or Redis"]:::infra
        RM["RetryManager\nExponential backoff + jitter\nError classifier\nTransient vs permanent\nMax attempts then DLQ"]:::infra
    end

    DLQSTORE[("Dead Letter Queue\nMemory or Redis\nStores: notification + reason\nDLQRetryCount · DLQLastRetryAt\nCRUD · List · Count · Update")]:::store

    DLQW["DLQ Retry Worker\nBackground goroutine\nPolls DLQ every 30s default\nFilter: retryCount < max\nAND lastRetry + delay < now\nRe-routes via Router\nDirect Provider.Send\nOn fail: increment + DLQ.Update\nOn exhaust: Status = Dead"]:::worker

    subgraph OBSERVE["Observability"]
        direction LR
        LOG["Logger\nStdout or Structured\nDebug · Info · Warn\nError · Fatal"]:::infra
        MET["Metrics\nLog or Prometheus\nCounters · Gauges\nHistograms · Durations"]:::infra
    end

    PROVIDER(["Provider.Send\n25 adapters · 11 channels"]):::entry

    CALLER --> SERVICE
    SEND -->|"Process"| ADMISSION
    S4 -->|"validated"| SEND
    SEND -->|"RouteWithContext"| ROUTE
    ROUTE -->|"selected provider"| SEND
    SEND -->|"EnqueueScoped"| QUEUE
    QUEUE -->|"DequeueScopedBlocking"| WLOOP
    WLOOP -->|"Wait"| RL
    WLOOP -->|"Call"| CB
    CB -->|"fn"| PROVIDER
    WLOOP -->|"ShouldRetry"| RM
    RM -->|"re-enqueue with NotBefore"| QUEUE
    RM -->|"exhausted"| DLQSTORE
    WLOOP -->|"circuit open or expired"| DLQSTORE
    WLOOP -.->|"RecordSuccess / RecordFailure"| HC
    DLQW -->|"Poll eligible"| DLQSTORE
    DLQW -->|"RouteWithContext"| ROUTE
    DLQW -->|"Provider.Send"| PROVIDER
    DLQW -->|"still failing"| DLQSTORE
    SERVICE -.-> OBSERVE
    DISPATCH -.-> OBSERVE
    DLQW -.-> OBSERVE
```

| Component | Location | Notes |
|---|---|---|
| Admission Pipeline | `internal/core/admission` | 4 stages in fixed order |
| NotificationService | `internal/core/service` | Central orchestrator; owns status map and cancel set |
| Router + Registry | `internal/core/router` | Registry is write-once at bootstrap; health state transitions at runtime |
| HealthChecker | `internal/core/router` | Degraded @ 3 failures, Unhealthy @ 5; reset on any success |
| Dispatcher | `internal/core/worker` | 1 per (channel × provider); owns 3 priority worker pools |
| Worker | `internal/core/worker` | Stateless goroutine; all retry/cancel state lives on the Notification struct |
| DLQ Retry Worker | `internal/core/worker` | Single background goroutine; re-routes through same Router |
| RetryManager | `internal/core/retry` | Exponential backoff with full-jitter; classifies transient vs permanent |
| Bootstrap | `internal/bootstrap` | Single `Build(Params) → Result` wiring point; no global state |

---

## Operational Flow

End-to-end lifecycle of a single notification from `Send()` through async delivery and DLQ recovery.

```mermaid
flowchart TD
    classDef term    fill:#1168BD,color:#fff,stroke:#0E5AA7
    classDef decide  fill:#E8A317,color:#000,stroke:#C68E17
    classDef action  fill:#2D882D,color:#fff,stroke:#226622
    classDef fail    fill:#AA3939,color:#fff,stroke:#882E2E
    classDef store   fill:#4B0082,color:#fff,stroke:#3A0066
    classDef observe fill:#555555,color:#fff,stroke:#333333

    START(["hashigo.Send(ctx, notif)"]):::term

    CHK_CLOSED{"Library\nclosed?"}:::decide
    CHK_CTX{"ctx\ncancelled?"}:::decide
    CHK_NIL{"notif\nnil?"}:::decide
    CHK_EXPIRED_PRE{"Expires < now?"}:::decide
    ERR_CLOSED(["ErrClosed"]):::fail
    ERR_CTX(["ctx.Err()"]):::fail
    ERR_NIL(["ErrNilNotification"]):::fail
    ERR_EXP(["ErrExpired"]):::fail

    PIPELINE["Admission Pipeline\nIdempotency → Sanitize\nEnrich → Validate"]:::action
    CHK_PIPE{"Pipeline\nerror?"}:::decide
    ERR_PIPE(["Return error\nErrDuplicate · ErrInvalid\netc."]):::fail

    ROUTE["Router.RouteWithContext\nClassify providers by health\nSelect best available"]:::action
    CHK_ROUTE{"Route\nerror?"}:::decide
    ERR_ROUTE(["ErrNoHealthyProvider"]):::fail

    ENQUEUE["EnqueueScoped\n(providerName, priority, notif)"]:::action
    CHK_FULL{"Queue\nfull?"}:::decide
    ERR_FULL(["ErrQueueFull"]):::fail
    RETURN_ID(["Return notificationID"]):::term

    DEQUEUE["DequeueScopedBlocking\nWorker goroutine receives notif"]:::action

    CHK_CANCEL{"IsCancelled\n(notif.ID)?"}:::decide
    DISCARD["Discard silently"]:::observe

    CHK_NOTBEFORE{"NotBefore\n> now?"}:::decide
    SLEEP["Sleep 50ms\nRe-enqueue scoped\ncontinue loop"]:::action

    CHK_EXPIRE{"IsExpired?"}:::decide
    DLQ_EXP["DLQ.Add\nreason: expired"]:::store

    RL["RateLimiter.Wait\n(providerName)"]:::action
    CHK_RL{"RL\nerror?"}:::decide
    REENQ_RL["Re-enqueue scoped\n(retry later)"]:::action

    CB["CircuitBreaker.Call\n(providerName, fn)"]:::action
    CHK_CB{"ErrCircuitOpen?"}:::decide
    DLQ_CB["DLQ.Add\nreason: circuit breaker open"]:::store

    SEND["Provider.Send\n(ctx, notification)"]:::action
    CHK_SEND{"Send\nsuccess?"}:::decide

    REC_OK["RecordSuccess(provider)\nHealthChecker reset counters"]:::observe
    REC_FAIL["RecordFailure(provider, err)\nHealthChecker increment"]:::observe

    RETRY["RetryManager.ShouldRetry\n(notif, err, attempt)\nClassify: transient vs permanent"]:::action
    CHK_RETRY{"Should\nretry?"}:::decide
    SET_NOTBEFORE["Set NotBefore = now + backoff\nExponential + jitter\nRe-enqueue scoped"]:::action
    DLQ_EXHAUST["DLQ.Add\nreason: retries exhausted"]:::store

    DONE(["Notification Delivered"]):::term

    subgraph DLQWORKER["DLQ Retry Worker — background goroutine"]
        direction TB
        POLL["Poll DLQ every 30s"]:::action
        FILTER{"DLQRetryCount < max\nAND lastRetry + delay < now?"}:::decide
        SKIP["Skip\n(not eligible)"]:::observe
        DLQROUTE["Router.RouteWithContext\n(may pick different provider)"]:::action
        DLQSEND["Provider.Send\n(ctx, notification)"]:::action
        CHK_DLQSEND{"Send\nsuccess?"}:::decide
        DLQOK["DLQ.Remove\nStatus = Sent"]:::action
        DLQFAIL["DLQ.Update\nIncrement DLQRetryCount\nSet DLQLastRetryAt"]:::action
        CHK_DLQMAX{"DLQRetryCount\n>= max?"}:::decide
        DLQDEAD["Status = Dead\nDLQ.Update"]:::fail
        POLL --> FILTER
        FILTER -->|"eligible"| DLQROUTE
        FILTER -->|"skip"| SKIP
        DLQROUTE --> DLQSEND
        DLQSEND --> CHK_DLQSEND
        CHK_DLQSEND -->|"success"| DLQOK
        CHK_DLQSEND -->|"fail"| DLQFAIL
        DLQFAIL --> CHK_DLQMAX
        CHK_DLQMAX -->|"yes"| DLQDEAD
        CHK_DLQMAX -->|"no"| POLL
        DLQOK --> POLL
    end

    START --> CHK_CLOSED
    CHK_CLOSED -->|"yes"| ERR_CLOSED
    CHK_CLOSED -->|"no"| CHK_CTX
    CHK_CTX -->|"yes"| ERR_CTX
    CHK_CTX -->|"no"| CHK_NIL
    CHK_NIL -->|"yes"| ERR_NIL
    CHK_NIL -->|"no"| CHK_EXPIRED_PRE
    CHK_EXPIRED_PRE -->|"yes"| ERR_EXP
    CHK_EXPIRED_PRE -->|"no"| PIPELINE
    PIPELINE --> CHK_PIPE
    CHK_PIPE -->|"error"| ERR_PIPE
    CHK_PIPE -->|"ok"| ROUTE
    ROUTE --> CHK_ROUTE
    CHK_ROUTE -->|"error"| ERR_ROUTE
    CHK_ROUTE -->|"ok"| ENQUEUE
    ENQUEUE --> CHK_FULL
    CHK_FULL -->|"yes"| ERR_FULL
    CHK_FULL -->|"no"| RETURN_ID
    RETURN_ID -.->|"async background"| DEQUEUE
    DEQUEUE --> CHK_CANCEL
    CHK_CANCEL -->|"yes"| DISCARD
    CHK_CANCEL -->|"no"| CHK_NOTBEFORE
    CHK_NOTBEFORE -->|"yes"| SLEEP
    SLEEP -.->|"next loop"| DEQUEUE
    CHK_NOTBEFORE -->|"no"| CHK_EXPIRE
    CHK_EXPIRE -->|"yes"| DLQ_EXP
    CHK_EXPIRE -->|"no"| RL
    RL --> CHK_RL
    CHK_RL -->|"error"| REENQ_RL
    REENQ_RL -.->|"next dequeue"| DEQUEUE
    CHK_RL -->|"ok"| CB
    CB --> CHK_CB
    CHK_CB -->|"open"| DLQ_CB
    CHK_CB -->|"ok"| SEND
    SEND --> CHK_SEND
    CHK_SEND -->|"success"| REC_OK
    CHK_SEND -->|"fail"| REC_FAIL
    REC_OK --> DONE
    REC_FAIL --> RETRY
    RETRY --> CHK_RETRY
    CHK_RETRY -->|"yes"| SET_NOTBEFORE
    SET_NOTBEFORE -.->|"next dequeue"| DEQUEUE
    CHK_RETRY -->|"no"| DLQ_EXHAUST
    DLQ_EXP -.->|"eligible"| DLQWORKER
    DLQ_CB -.->|"eligible"| DLQWORKER
    DLQ_EXHAUST -.->|"eligible"| DLQWORKER
```

| Phase | What happens | Sync/Async |
|---|---|---|
| Pre-flight guards | 4 checks: closed, ctx, nil, pre-expired | Sync — returns error immediately |
| Admission pipeline | Idempotency, Sanitize, Enrich, Validate | Sync — returns error immediately |
| Route selection | Pick healthy provider from registry | Sync — returns error if all unhealthy |
| Enqueue | Push into priority-scoped queue lane | Sync — returns `notificationID` |
| Worker dequeue | Blocking pop by provider+priority | Async |
| Worker guards | Cancel check, NotBefore deferral, expiry | Async |
| Rate limit + Circuit breaker | Back-pressure before provider call | Async |
| Provider.Send | Actual delivery attempt | Async |
| Retry loop | Exponential backoff, re-enqueue with `NotBefore` | Async |
| DLQ | Stores failed notifications for recovery | Async |
| DLQ Retry Worker | Periodic re-attempt via fresh route | Async — background goroutine |

---

## Sequence Diagram — Async Send Flow

Detailed actor-level view of a single `Send()` call from caller through admission, queuing, and async worker delivery.

```mermaid
sequenceDiagram
    autonumber
    actor Caller
    participant H as Hashigo
    participant P as Admission Pipeline
    participant R as Router
    participant Q as Priority Queue
    participant W as Worker
    participant RL as RateLimiter
    participant CB as CircuitBreaker
    participant Prov as Provider
    participant RM as RetryManager
    participant DLQ as Dead Letter Queue

    Caller->>+H: Send(ctx, notification)

    rect rgb(220, 240, 255)
        Note over H,P: Pre-flight + Admission (synchronous)
        H->>H: Guard checks (closed / ctx / nil / expired)
        H->>+P: Process(notification)
        P->>P: IdempotencyStage — reject duplicate key
        P->>P: SanitizerStage — strip XSS / script tags
        P->>P: EnricherStage — assign ULID, defaults
        P->>P: ValidatorStage — channel-specific rules
        P-->>-H: enriched notification
    end

    rect rgb(220, 255, 220)
        Note over H,R: Route selection (synchronous)
        H->>+R: RouteWithContext(ctx, channel)
        R->>R: Classify providers by health state
        R->>R: Select Healthy first, fallback Degraded
        R-->>-H: selected provider
    end

    H->>+Q: EnqueueScoped(provider, priority, notif)
    Q-->>-H: ok
    H-->>-Caller: notificationID (async handoff)

    rect rgb(255, 245, 220)
        Note over W,DLQ: Async worker processing loop
        Q->>+W: DequeueScopedBlocking(provider, priority)

        alt notification cancelled
            W->>W: IsCancelled → discard silently
        else NotBefore in future
            W->>Q: Re-enqueue scoped (sleep 50ms)
        else notification expired
            W->>DLQ: Add(notif, "expired")
        else ready to send
            W->>+RL: Wait(providerName)
            RL-->>-W: ok

            W->>+CB: Call(providerName, fn)
            CB->>+Prov: Send(ctx, notification)

            alt send success
                Prov-->>-CB: nil
                CB-->>-W: nil
                W->>R: RecordSuccess(provider)
                Note over W: Notification delivered ✓
            else send failure
                Prov-->>CB: error
                CB-->>W: error
                W->>R: RecordFailure(provider, err)
                W->>+RM: ShouldRetry(notif, err, attempt)
                alt retry eligible
                    RM-->>-W: true + backoff duration
                    W->>W: Set NotBefore = now + backoff
                    W->>Q: Re-enqueue scoped
                else retries exhausted
                    RM-->>W: false
                    W->>DLQ: Add(notif, "retries exhausted")
                end
            end
        end
        deactivate W
    end
```

---

## Sequence Diagram — DLQ Retry Flow

How the background DLQ Retry Worker recovers failed notifications, potentially routing to a different provider.

```mermaid
sequenceDiagram
    autonumber
    participant DW as DLQ Retry Worker
    participant DLQ as Dead Letter Queue
    participant R as Router
    participant HC as HealthChecker
    participant Prov as Provider

    loop Every 30 seconds
        DW->>+DLQ: List() — fetch all entries

        loop For each DLQ entry
            DW->>DW: Check DLQRetryCount < maxRetries
            DW->>DW: Check lastRetryAt + delay < now

            alt not eligible
                DW->>DW: Skip entry
            else eligible for retry
                DW->>+R: RouteWithContext(ctx, channel)
                Note over R,HC: May select different provider<br/>than original failure
                R->>HC: Get health states
                HC-->>R: provider health map
                R-->>-DW: selected provider

                DW->>+Prov: Send(ctx, notification)

                alt send success
                    Prov-->>-DW: nil
                    DW->>DLQ: Remove(notif.ID)
                    DW->>DLQ: Update status = Sent
                    Note over DW: Recovered from DLQ ✓
                else send failure
                    Prov-->>DW: error
                    DW->>+DLQ: Update(notif.ID)
                    Note over DLQ: Increment DLQRetryCount<br/>Set DLQLastRetryAt = now
                    DLQ-->>-DW: ok

                    alt DLQRetryCount >= maxRetries
                        DW->>DLQ: Update status = Dead
                        Note over DW,DLQ: Permanently dead — no more retries
                    end
                end
            end
        end
        deactivate DLQ
    end
```

---

## Concurrency Model

```
hashigo.New()
  └── Bootstrap.Build()
        └── For each (channel, provider) pair:
              └── Dispatcher.Start()
                    ├── High priority pool   → 10 Worker goroutines (default)
                    ├── Medium priority pool →  5 Worker goroutines (default)
                    └── Low priority pool    →  2 Worker goroutines (default)
        └── DLQRetryWorker.Start()  (1 goroutine)
```

- **Worker counts** are configurable per-channel via `WithWorkerCounts(channel, high, med, low)`
- **Workers are stateless** — all retry/cancel state lives on the `Notification` struct or in the status map
- **Graceful shutdown** via `Close()` cancels the root context; all blocking dequeues unblock; `Close()` waits for all workers to drain
- **ScopedQueue** ensures a worker for `providerA` never dequeues work intended for `providerB`

---

## Resilience Architecture

### Two-tier retry

| Tier | Mechanism | Scope | Storage |
|---|---|---|---|
| Tier 1 | In-queue exponential backoff via `NotBefore` | Per worker | Queue / `Notification.NotBefore` |
| Tier 2 | DLQ Retry Worker | Across all providers | DLQ store |

### Circuit Breaker states

```
Closed ──(5 consecutive fails)──► Open ──(half-open probe success)──► Closed
                                     └──(probe fails)────────────────► Open
```

### Idempotency

- Key: `Notification.IdempotencyKey` (caller-supplied)
- Window: 24 hours TTL · Max entries: 500K (lazy eviction on write)
- Guarantees exactly-once admission per key per window

---

## Package Map

```
github.com/abhipray-cpu/hashigo
├── pkg/
│   ├── hashigo/             Public API — Hashigo struct, New(), Send(), Close(), Options, Config
│   ├── domain/              Pure domain types — Notification, Channel, Priority, Status
│   └── ports/
│       ├── inbound/         NotificationService, BatchProcessor, DLQManager interfaces
│       └── outbound/        Queue, ScopedQueue, Provider, DLQ, CircuitBreaker, RateLimiter,
│                            RetryManager, Pipeline, Router, Logger, Metrics interfaces
├── internal/
│   ├── bootstrap/           Build(Params) → Result wiring function
│   ├── core/
│   │   ├── admission/       Pipeline, IdempotencyStage, SanitizerStage, EnricherStage, ValidatorStage
│   │   ├── router/          Router, Registry, HealthChecker
│   │   ├── service/         NotificationService implementation
│   │   ├── worker/          Dispatcher, Pool, Worker, DLQRetryWorker
│   │   └── retry/           Manager (backoff + classifier)
│   └── adapters/
│       ├── queue/           MemoryQueue (ring buffer), RedisQueue (BRPOP), ScopedQueue wrappers
│       ├── dlq/             MemoryDLQ, RedisDLQ
│       ├── circuit_breaker/ LocalCircuitBreaker, RedisCircuitBreaker
│       ├── rate_limiter/    LocalRateLimiter, RedisRateLimiter
│       ├── metrics/         LogMetrics, PrometheusMetrics
│       ├── logger/          StdoutLogger, StructuredLogger
│       └── providers/       25 provider adapters across 11 channels
└── test/                    Integration tests, fuzz targets, benchmarks, chaos tests
```

---

