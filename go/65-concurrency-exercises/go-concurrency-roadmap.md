# Go Concurrency Interview Roadmap

**Version:** 1.0 — 2026-12-10  
**Target:** Senior Go Backend / Go + Kubernetes / Go + Networking  
**Curriculum:** 25 Building Blocks + 40 Coding Challenges

## Progress

| Group | Total | Completed | Needs repetition | Mastered |
|---|---:|---:|---:|---:|
| Building Blocks | 25 | 0 | 0 | 0 |
| Coding Challenges | 40 | 0 | 1 | 0 |
| **Total** | **65** | **0** | **1** | **0** |

## Practice and tracking rules

- Building Blocks: 5–15 minutes each. Coding Challenges: usually 20–45 minutes each; larger advanced tasks may take longer or be scoped to a subset in mock interviews.
- Status: Not started / Failed / Needs repetition / Completed / Mastered. Completed means an independent correct solution; Mastered means a subsequent independent timed solution.
- Mark Needs repetition after a failed, assisted, or materially flawed attempt. Completed and Needs repetition may coexist if a correct solution still needs reinforcement.
- Attempt count includes independent submissions, including failed attempts. Review notes record date, outcome, and actual issues; do not mark unseen work complete.
- Priorities: Core = mandatory foundations; High = interview focus; Advanced = supplementary depth. All 65 belong to the curriculum.
- For mock live coding: use an unfamiliar variation, hide the pattern name, give only requirements and clarify the contract when asked. No hints unless requested. Target 25–30 minutes.
- Review correctness, races, deadlocks, goroutine leaks, ownership, cancellation, backpressure, shutdown and tests. Use `go test -race` where practical.
- Unless a task specifies otherwise, validate positive capacities and durations, define close semantics and error handling, and use cooperative context cancellation for user callbacks. Do not assume a context can forcibly interrupt arbitrary code.
- The Markdown file is the canonical progress record. Update its summary and individual task records together. Memory is a backup for the curriculum and key progress, not an exact file store.

## Part 1 — Concurrency Building Blocks (25)

### BB-01 — Fan-in

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Merge an arbitrary number of input channels into one output channel. Forward every value exactly once, preserve order within each input, and close the output after all inputs close. Support cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-02 — Fan-out

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Distribute jobs from one input channel among N concurrent workers. Each job must be processed exactly once. Workers must terminate when input closes or cancellation occurs.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-03 — Channel Multiplexer

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Forward values from two independently closing channels to a single output. Continue processing the remaining channel after either input closes; avoid busy loops and support cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-04 — Semaphore

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a concurrency limiter with Acquire(ctx) and Release(). At most N acquisitions may be active. A waiting acquisition must return when its context is cancelled.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-05 — WaitGroup Synchronization

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Run N independent functions concurrently and wait for every function to finish before returning. Handle an empty input and ensure no worker remains running on normal return.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-06 — Context Cancellation

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a producer that emits sequential integers until its context is cancelled. It must terminate even when no receiver is consuming its output.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-07 — Cancellation Propagation

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a three-stage processing pipeline using a shared context. Cancellation must stop all stages, including stages blocked on sending or receiving.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-08 — Timeout Handling

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a function that waits for a result from a channel, returning the result, a timeout error, or a context cancellation error. Handle a closed result channel explicitly.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-09 — Timer Start / Stop / Reset

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a resettable inactivity alarm. An activity notification restarts the deadline; the alarm emits one notification after inactivity and can be rearmed. Stop must terminate the component without stale notifications.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-10 — Dynamic Select with Nil Channels

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a forwarding loop controlled by pause and resume commands. While paused, do not consume input; still handle control commands and cancellation. Avoid polling.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-11 — Periodic Execution with Ticker

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Execute a callback periodically until cancellation. Do not overlap callback executions. Define what happens when a callback takes longer than the interval.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-12 — Channel Ownership and Closing

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Start multiple producers that send values into a shared output. Ensure the output closes exactly once after every producer exits, including cancellation, without send-on-closed-channel panics.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-13 — Thread-Safe Counter

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement Inc(), Add(delta), Value(), and Reset() for a shared counter. All methods must be safe under concurrent calls and individually atomic in their observable behavior.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-14 — Thread-Safe Map

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a generic map with Get, Set, Delete and Snapshot. Concurrent readers and writers must be safe; modifying a returned snapshot must not modify the original map.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-15 — Atomic Operations

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a bounded counter using atomic operations. TryIncrement must return false at the configured maximum; Decrement must never reduce the value below zero.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-16 — One-Time Initialization

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a lazily initialized shared resource. Concurrent callers of Get must trigger the initializer exactly once and receive the same result or initialization error.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-17 — Blocking Queue with sync.Cond

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a bounded FIFO queue using sync.Cond. Put blocks when full and Get blocks when empty. Close wakes all waiters; existing items remain available for draining.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-18 — Concurrent State Ownership

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement an in-memory key-value store whose state belongs to one background goroutine. Support concurrent Get, Set, Delete and Close calls; accepted requests must receive a response.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-19 — First Successful Response

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Execute several functions concurrently and return the first successful result. Cancel the remaining work, handle the case where every function fails, and avoid blocked result senders.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-20 — Ordered Result Collection

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Process an input slice concurrently with a configurable concurrency limit. Return results in the original input order regardless of completion order. Handle empty input and cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-21 — Error Propagation

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Run multiple context-aware tasks concurrently. Return the first observed non-nil error, cancel the other tasks, and wait for all started tasks to finish.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-22 — Backpressure

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a bounded submission buffer with blocking Submit(ctx, item) and nonblocking TrySubmit(item). A full buffer must not grow; closing must unblock waiting producers and consumers.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-23 — Graceful Shutdown

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a background service with Start, Submit and Close. Stop accepting new work during shutdown, finish accepted work, and make repeated or concurrent Close calls safe.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-24 — Retry with Exponential Backoff

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement Retry(ctx, maxAttempts, initialDelay, maxDelay, fn). Retry failed operations with capped exponential delays; stop on success, exhaustion or cancellation, including during a delay.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-25 — Keyed Locking

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement Lock(key) returning an unlock function. Operations on the same key must be mutually exclusive while different keys can proceed independently. Reclaim entries when no caller holds or waits for a key.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Part 2 — Concurrency Coding Challenges (40)

### CC-01 — Batch Processor

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a thread-safe metrics ingestion client with Add(Event) and Close(). Invoke sendBatch([]Event) when N events accumulate or T elapses since the first event in the current batch, whichever comes first. Do not send empty batches. Support concurrent producers and flush accepted events on shutdown. Define admission and callback behavior.

- [ ] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Failed (interview attempt; self-assessed)
- **Attempts:** 1
- **Review notes:** 2026-12-10: Interview attempt was incomplete: nil channels, missing append, incorrect timer initialization, unsynchronized timer access, missing flush/callback. Actual interviewer outcome unknown. Repeat independently.

### CC-02 — Worker Pool

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a pool of N workers with Submit(ctx, job) and Close(). Jobs enter a bounded queue and are executed exactly once if accepted. Limit simultaneous execution to N and drain accepted work on shutdown. Define how submissions after close are rejected.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-03 — Concurrent TTL Cache

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Set(key,value,ttl), Get(key), Delete(key) and Close(). Expired entries must never be returned. Periodically reclaim expired entries in the background. Support concurrent callers and terminate the cleaner on shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-04 — Singleflight

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Do(ctx,key,fn) to coalesce concurrent calls for the same key into one computation. Share the result or error among waiting callers, allow different keys to execute concurrently, and allow waiters to cancel independently. Completed computations must not be cached indefinitely.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-05 — Token Bucket Rate Limiter

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a concurrent rate limiter with Allow() and Wait(ctx). Support a configurable token refill rate and burst capacity. Never exceed the configured bucket capacity; waiting calls must support cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-06 — Sliding Window Rate Limiter

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Allow(key) allowing at most N accepted requests per key in any rolling interval T. Support concurrent callers, independent keys, expiry of old timestamps, and reclamation of inactive keys.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-07 — Concurrent HTTP Fetcher

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement FetchAll(ctx, urls, limit) using HTTP GET. Limit in-flight requests, return status or error for each URL in input order, close response bodies, and propagate cancellation. One request failure must not stop unrelated requests.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-08 — Publish / Subscribe

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement an in-process event bus with Subscribe(topic), Publish(topic,event), Unsubscribe and Close. Support concurrent operations, independent topics, and bounded subscriber buffers. Define slow-subscriber behavior; never send to a closed subscription.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-09 — Bounded Blocking Queue

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a reusable bounded FIFO queue with Put(ctx,item), Get(ctx) and Close(). Multiple producers and consumers must be supported. Waiting operations must be cancellable, closing must wake waiters, and existing items must be drainable.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-10 — Parallel Ordered Processing

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a streaming Transform(ctx,input,N,fn) with at most N simultaneous transformations and output in original input order. Bound outstanding work even if an early item is slow. Define error handling and terminate on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-11 — Debouncer

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Trigger() and Close() for a callback that runs only after no new triggers arrive for duration T. Concurrent triggers must safely reset the inactivity deadline. Avoid overlapping callbacks and define shutdown behavior for pending work.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-12 — Throttler

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a concurrent event handler that invokes a callback at most once per interval T. Deliver the first eligible event immediately and retain only the latest suppressed event for later delivery. Define cancellation and shutdown behavior.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-13 — Retrying Job Executor

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement an executor for independent jobs that may fail transiently. Limit concurrency, retry each job with capped exponential backoff and a maximum attempt count, report final outcomes, and support cancellation while waiting or executing.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-14 — Concurrent LRU Cache

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Get, Put, Delete and Len for a bounded LRU cache. Access updates recency, insertion evicts the least recently used entry when full, and operations must be safe concurrently. Target O(1) time per ordinary operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-15 — Error Group

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a group with Go(func(context.Context) error), Wait() and a configurable concurrency limit. The first non-nil error cancels the group; Wait returns after all accepted functions exit. Define submission behavior after Wait begins.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-16 — Hedged Request Client

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a client that starts one request and, if it has not succeeded after delay T, starts a request to a second endpoint. Return the first success, cancel the loser, and report failure if both fail. Handle cancellation and ensure no leaked goroutines.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-17 — Concurrent Processing Pipeline

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Build a streaming pipeline that reads jobs, transforms them using N workers, and writes results to a sink. Use bounded buffers between stages, propagate the first fatal error, cancel all stages, and ensure normal completion drains the pipeline.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-18 — Background Scheduler

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement a scheduler that registers periodic jobs by ID, supports removal, and executes each job at its configured interval. Do not overlap executions of the same job. Different jobs may run concurrently. Support concurrent registration and graceful shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-19 — Connection Pool

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Implement Acquire(ctx), Release(resource) and Close() for a reusable pool of at most N connections. Create resources lazily, handle creation failures, support waiting callers and ensure idle and returned resources are closed correctly during shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-20 — Circuit Breaker

**Priority:** High · **Target time:** 20–35 min

**Requirements:** Wrap a concurrent operation with Closed, Open and Half-open states. Open after N consecutive failures, reject calls for T, allow one trial call in Half-open, and transition based on its result. Do not hold a global lock while invoking the operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-21 — Sharded Concurrent Map

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a concurrent key-value map partitioned across configurable shards. Provide Get, Set, Delete and an atomic Update(key,fn). Operations on unrelated shards should proceed independently; document the consistency of any aggregate operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-22 — Priority Worker Pool

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a bounded worker pool that selects the highest-priority queued job, preserving FIFO order within each priority. Support concurrent submission, cancellation and graceful shutdown. Running jobs need not be preempted.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-23 — Async Logger

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a concurrent logger that writes messages to an io.Writer from a background worker. Bound the queue, define overload behavior, batch writes where practical, surface writer errors and flush accepted messages on Close.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-24 — Cache Stampede Prevention

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a cache with expiration and GetOrLoad(ctx,key,loader). Concurrent misses for one key must share one load; unrelated keys may load concurrently. Do not cache failures; support waiter cancellation and expiry.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-25 — Graceful Shutdown Coordinator

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a coordinator for several background components. Stop admission, invoke component shutdown in dependency order, wait for completion and enforce a global deadline. Return shutdown errors and handle concurrent shutdown requests.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-26 — Batch Processor with Retry

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Build a bounded batch ingestion client that flushes by count or age and retries failed sends with capped backoff. Preserve batch contents across retries; define ordering, terminal failure reporting, cancellation and shutdown behavior. State delivery guarantees when a remote request outcome is uncertain.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-27 — Batch Processor with Backpressure

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement batching by size or age with an explicit maximum number of outstanding events, including queued and in-flight work. Slow sends must not cause unbounded memory growth. Provide cancellable submission and define whether shutdown drains or rejects remaining work.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-28 — Resizable Worker Pool

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a worker pool supporting Resize(n) at runtime. Increasing size adds workers; decreasing size retires workers without losing accepted jobs. Support concurrent Submit, Resize and Close; define the concurrency guarantee during a resize.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-29 — Worker Pool with Per-Task Timeout

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a bounded pool executing context-aware jobs with individual deadlines. Define when each timeout starts, report timeout separately from execution error, and cancel queued or running work when the parent context is cancelled.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-30 — Concurrent Ring Buffer

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement a fixed-capacity FIFO ring buffer for multiple producers and consumers. Support nonblocking TryPush and TryPop and cancellable blocking Push and Pop. Preserve ordering, avoid lost wakeups, and support safe closure.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-31 — Delayed Task Queue

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement Schedule(id,runAt,task), Cancel(id) and Close(). Dispatch due tasks to a bounded executor, wake promptly when an earlier task is scheduled, and define cancellation of already dispatched tasks. Avoid periodic polling.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-32 — Event Aggregator

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Aggregate concurrent events by key into time windows. Emit per-key counts and sums when a window expires or reaches a configured limit. Bound active state, define late-event handling, and flush accepted data on shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-33 — Periodic Metrics Collector

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Collect metrics from multiple context-aware sources on a fixed schedule. Bound concurrent collection, enforce per-source deadlines, report partial failures, prevent overlapping collection rounds, and stop cleanly on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-34 — Concurrent Health Checker

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Periodically check a dynamic set of endpoints with a concurrency limit and per-check timeout. Support registration, removal and consistent status snapshots. Removed endpoints must not be resurrected by late check results.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-35 — TCP Connection Handler

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Implement a TCP server with a limit on active connections and idle read deadlines. Process newline-delimited messages, close connections on errors, and shut down the listener and active connections without leaking goroutines.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-36 — Concurrent Load Balancer

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Implement a round-robin backend selector with concurrent requests and dynamic backend registration, removal and health updates. Skip unhealthy backends and return an explicit error if none are available. Define behavior for selections already in flight.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-37 — Heartbeat Monitor

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Track heartbeats from multiple clients. Mark a client unavailable after T without a heartbeat and notify once per state transition. A new heartbeat restores availability. Handle concurrent updates, removal and shutdown without stale timeout notifications.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-38 — Kubernetes-style Work Queue

**Priority:** High · **Target time:** 30–45 min

**Requirements:** Implement a keyed work queue with Add(key), Get(ctx), Done(key) and Close(). Deduplicate queued keys, prevent simultaneous processing of the same key, and requeue a key updated during processing. Support multiple workers and define draining behavior.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-39 — Reconciliation Loop

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Build an in-memory controller that reconciles desired and observed resources using a keyed queue. Coalesce repeated updates, retry transient reconciliation failures with backoff, permit different keys to run concurrently, and stop cleanly on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-40 — Resource Watcher

**Priority:** Advanced · **Target time:** 30–45 min

**Requirements:** Implement an in-memory resource store with List() and Watch(fromVersion). Emit ordered versioned change events, support concurrent mutations and subscribers, and provide bounded history. Report when a subscriber must relist rather than silently losing events; support cancellation and closure.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Mock interview log

| Date | Task ID / variation | Time | Outcome | Follow-up |
|---|---|---|---|---|
| — | — | — | — | — |

## Revision history

- 2026-12-10: Replaced earlier 30-task list with the agreed 25 + 40 curriculum. Recorded the known unsuccessful initial Batch Processor implementation; no other previous practice was counted as verified completion in this curriculum.
