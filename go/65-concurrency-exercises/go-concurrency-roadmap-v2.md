# Go Concurrency Interview Roadmap

**Version:** 2.0 — 2026-12-11  
**Target:** Senior Go Backend / Go + Kubernetes / Go + Networking  
**Curriculum:** 25 Building Blocks + 40 Coding Challenges

## Progress

| Group | Total | Completed | Needs repetition | Mastered |
|---|---:|---:|---:|---:|
| Building Blocks | 25 | 11 | 5 | 0 |
| Coding Challenges | 40 | 0 | 1 | 0 |
| **Total** | **65** | **11** | **6** | **0** |

## Practice and tracking rules

- Building Blocks: 5–15 minutes each. Coding Challenges: usually 20–45 minutes each; larger advanced tasks may take longer or be scoped to a subset in mock interviews.
- Status: Not started / Failed / Needs repetition / Completed / Mastered. Completed means an independent correct solution; Mastered means a subsequent independent timed solution.
- Mark Needs repetition when the learner requests it or agrees after review; never automatically for a fixable mistake or time overrun. Completed and Needs repetition may coexist if a correct solution still needs reinforcement.
- Attempt count includes independent submissions, including corrections and failed attempts where recorded. Review notes record date, outcome, and actual issues; do not mark unseen work complete.
- Priorities: Core = mandatory foundations; High = interview focus; Advanced = supplementary depth. All 65 belong to the curriculum.
- For mock live coding: use an unfamiliar variation, hide the pattern name, give only requirements and clarify the contract when asked. No hints unless requested. Target 25–30 minutes.
- Review only the stated requirements. Identify failing scenarios first; allow independent corrections. Do not reveal solutions or implementation hints unless explicitly requested. Use `go test -race` where practical.
- State assumptions and required behavior upfront. Do not add validation, cancellation, shutdown, error handling or edge cases that were not in the agreed task contract. Assume cooperative cancellation for callbacks when specified.
- The Markdown file is the canonical progress record. Update its summary and individual task records together. Memory is a backup for the curriculum and key progress, not an exact file store.

## Study order (version 2)

Permanent IDs are unchanged. Follow the order printed below, not numeric ID order. The first 12 exercises are historical and are not reassigned as new work. Their original written conditions are preserved; review notes identify differences in the actual interview-style variants used in chat.

**Next new task: BB-13 — Thread-Safe Counter.**

Repeat separately: BB-03, BB-04, BB-06, BB-09, BB-10, CC-01. CC-01 is also included in its normal challenge-stage position. Completed and Needs repetition may coexist.

## Part 1 — Concurrency Building Blocks (25)

**Historical block — BB-01 through BB-12**

### BB-01 — Fan-in

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Merge an arbitrary number of input channels into one output channel. Forward every value exactly once, preserve order within each input, and close the output after all inputs close. Support cancellation.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 1
- **Review notes:** 10/10; correct Fan-in. Actual exercise did not require context cancellation.

### BB-02 — Fan-out

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Distribute jobs from one input channel among N concurrent workers. Each job must be processed exactly once. Workers must terminate when input closes or cancellation occurs.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 1
- **Review notes:** 9/10; negative worker count edge case flagged; counted completed in chat. Actual exercise used one output channel per worker, without context.

### BB-03 — Channel Multiplexer

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Forward values from two independently closing channels to a single output. Continue processing the remaining channel after either input closes; avoid busy loops and support cancellation.

- [ ] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Needs repetition
- **Attempts:** 1
- **Review notes:** 20 min; initially nil input caused hang; solution was revealed prematurely. Repeat independently. Actual exercise had three inputs and no context.

### BB-04 — Semaphore

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a concurrency limiter with Acquire(ctx) and Release(). At most N acquisitions may be active. A waiting acquisition must return when its context is cancelled.

- [x] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Completed; needs repetition
- **Attempts:** 1
- **Review notes:** 10/10; correct buffered-channel semaphore. User requested repetition because semaphore semantics were not initially recalled. Actual exercise used blocking Acquire() without context.

### BB-05 — WaitGroup Synchronization

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Run N independent functions concurrently and wait for every function to finish before returning. Handle an empty input and ensure no worker remains running on normal return.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 1
- **Review notes:** 10/10; correct WaitGroup implementation.

### BB-06 — Context Cancellation

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a producer that emits sequential integers until its context is cancelled. It must terminate even when no receiver is consuming its output.

- [x] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Completed; needs repetition
- **Attempts:** 2
- **Review notes:** Initial blocked output send ignored cancellation; independently fixed. Actual exercise was a worker that doubles input values. User requested repetition.

### BB-07 — Cancellation Propagation

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a three-stage processing pipeline using a shared context. Cancellation must stop all stages, including stages blocked on sending or receiving.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 2
- **Review notes:** Initially omitted Wait(); independently fixed. Actual exercise used N periodic workers sharing a context.

### BB-08 — Timeout Handling

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a function that waits for a result from a channel, returning the result, a timeout error, or a context cancellation error. Handle a closed result channel explicitly.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 2
- **Review notes:** Independently fixed return-on-timeout behavior after contract clarification. Actual exercise executed a context-aware callback in a separate goroutine.

### BB-09 — Timer Start / Stop / Reset

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a resettable inactivity alarm. An activity notification restarts the deadline; the alarm emits one notification after inactivity and can be rearmed. Stop must terminate the component without stale notifications.

- [x] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Completed; needs repetition
- **Attempts:** 3
- **Review notes:** Initially stopped timer in outer function and handled only one select; fixed independently. User requested repetition.

### BB-10 — Dynamic Select with Nil Channels

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Implement a forwarding loop controlled by pause and resume commands. While paused, do not consume input; still handle control commands and cancellation. Avoid polling.

- [x] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Completed; needs repetition
- **Attempts:** 2
- **Review notes:** Initial attempt consumed input while paused, reversed control semantics and missed closed control. Final implementation correct; user requested repetition.

### BB-11 — Periodic Execution with Ticker

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Execute a callback periodically until cancellation. Do not overlap callback executions. Define what happens when a callback takes longer than the interval.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 1
- **Review notes:** 10/10; correct periodic execution; overlaps with BB-07, no repeat required.

### BB-12 — Channel Ownership and Closing

**Priority:** Core · **Target time:** 5–15 min

**Requirements:** Start multiple producers that send values into a shared output. Ensure the output closes exactly once after every producer exits, including cancellation, without send-on-closed-channel panics.

- [x] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Completed
- **Attempts:** 1
- **Review notes:** 10/10; correct shared output ownership and cancellation. Overlaps with earlier tasks; no repeat required.

## Stage B1 — Shared memory and synchronization

BB-13 → BB-14 → BB-15 → BB-16 → BB-17

### BB-13 — Thread-Safe Counter

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Mutex-protected shared state; atomicity of individual methods.

**Requirements:** Implement Inc(), Add(delta), Value(), and Reset() for a shared int64 counter using sync.Mutex. Every operation must be safe under concurrent calls. Do not use atomics in this exercise.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-14 — Thread-Safe Map

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Reader/writer synchronization and snapshot ownership.

**Requirements:** Implement a string-to-int map with Get, Set, Delete and Snapshot using sync.RWMutex. Readers may run concurrently; Snapshot returns an independent copy. No background goroutine is needed.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-15 — Atomic Operations

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Atomic read-modify-write with conditional bounds.

**Requirements:** Implement a bounded int64 counter using atomic operations only. TryIncrement() succeeds only below the configured maximum; TryDecrement() succeeds only above zero. Return whether the operation succeeded. Assume a positive maximum.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-16 — One-Time Initialization

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Exactly-once initialization, including error sharing.

**Requirements:** Implement lazy initialization of a shared resource. Concurrent Get() calls run the supplied initializer exactly once and receive the same result or initialization error. Use sync.Once; no retry is required.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-17 — Blocking Queue with sync.Cond

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Condition variables and wait/wake semantics.

**Requirements:** Implement a bounded FIFO queue with sync.Cond. Put waits when full; Get waits when empty. Assume a positive capacity and matching producers and consumers; no cancellation or Close is required in this building block.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Stage B2 — State ownership, flow control and lifecycle

BB-18 → BB-22 → BB-23

### BB-18 — Concurrent State Ownership

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Single-owner state and request/response messages.

**Requirements:** Implement a counter service whose state belongs exclusively to one background goroutine. Concurrent Add(delta) and Value() requests must receive a response. Use message passing rather than a mutex for the counter. Stop the service when its context is cancelled; in this exercise the caller finishes all requests before cancelling.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-22 — Backpressure

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Bounded admission and blocking versus nonblocking submission.

**Requirements:** Implement a bounded channel-based buffer with Submit(ctx,item), TrySubmit(item), and a receive-only output channel. Submit blocks when full and respects cancellation; TrySubmit returns false immediately when full. Assume positive capacity; closure is outside this exercise.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-23 — Graceful Shutdown

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Concurrent admission versus shutdown and draining accepted work.

**Requirements:** Implement a single-worker background executor with Submit(job) and Close(). Stop accepting new jobs on Close, finish all previously accepted jobs, and return only when the worker exits. Concurrent Submit and Close must be safe; repeated Close calls must be safe. Assume jobs return promptly.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Stage B3 — Coordination, failure handling and keyed synchronization

BB-20 → BB-21 → BB-19 → BB-24 → BB-25

### BB-20 — Ordered Result Collection

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Stable result ordering despite parallel completion.

**Requirements:** Process a slice of integers concurrently with a configurable positive concurrency limit. Apply a supplied function to each item and return results in the original input order. Assume the function returns promptly; no cancellation or streaming is required in this building block.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-21 — Error Propagation

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** First-error propagation and coordinated cancellation/join.

**Requirements:** Run a fixed slice of context-aware tasks concurrently. Cancel the shared child context on the first observed non-nil error, wait for every task to finish, and return that error. Return nil if all tasks succeed and the parent is not cancelled; otherwise return the parent context error if no task error was observed.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-19 — First Successful Response

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** First-success selection and cancellation of losing work.

**Requirements:** Run a nonempty slice of context-aware functions concurrently. Return the first successful result and cancel the remaining work. If all functions fail, return an error. Support parent cancellation; assume functions respect context cancellation and eventually return.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-24 — Retry with Exponential Backoff

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Cancellable delays, capped retry schedule.

**Requirements:** Implement Retry(ctx,maxAttempts,initialDelay,maxDelay,fn). Call fn immediately, retry failures with capped exponential delays, and return on success, exhaustion or cancellation, including during a delay. Assume valid positive parameters and a context-aware fn.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### BB-25 — Keyed Locking

**Priority:** Core · **Target time:** 5–15 min

**Learning objective:** Per-key mutual exclusion and lock-entry lifetime.

**Requirements:** Implement Lock(key) returning an unlock function. Calls using the same key must be mutually exclusive while different keys can proceed independently. Remove lock entries when no caller holds or waits for the key. Assume each returned unlock function is called exactly once.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Part 2 — Concurrency Coding Challenges (40)

## Stage C1 — Core interview challenges

CC-03 → CC-14 → CC-06 → CC-11 → CC-12 → CC-09 → CC-02 → CC-07 → CC-01 → CC-05 → CC-04 → CC-15

### CC-03 — Concurrent TTL Cache

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Combine shared-map access, expiration, and a background cleaner.

**Requirements:** Implement Set(key,value,ttl), Get(key), Delete(key) and Close(). Expired entries must never be returned. Periodically reclaim expired entries in the background. Support concurrent callers and terminate the cleaner on shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-14 — Concurrent LRU Cache

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Maintain map/list consistency during concurrent mutations.

**Requirements:** Implement Get, Put, Delete and Len for a bounded LRU cache. Access updates recency, insertion evicts the least recently used entry when full, and operations must be safe concurrently. Target O(1) time per ordinary operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-06 — Sliding Window Rate Limiter

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Maintain independent rolling request histories by key.

**Requirements:** Implement Allow(key) allowing at most N accepted requests per key in any rolling interval T. Support concurrent callers, independent keys, expiry of old timestamps, and reclamation of inactive keys.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-11 — Debouncer

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Support concurrent Trigger calls and lifecycle of a resettable callback.

**Requirements:** Implement Trigger() and Close() for a callback that runs only after no new triggers arrive for duration T. Concurrent triggers must safely reset the inactivity deadline. Avoid overlapping callbacks and define shutdown behavior for pending work.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-12 — Throttler

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Leading/trailing delivery with suppression of intermediate events.

**Requirements:** Implement a concurrent event handler that invokes a callback at most once per interval T. Deliver the first eligible event immediately and retain only the latest suppressed event for later delivery. Define cancellation and shutdown behavior.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-09 — Bounded Blocking Queue

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Extend the basic condition-variable queue with cancellable waits and closure.

**Requirements:** Implement a reusable bounded FIFO queue with Put(ctx,item), Get(ctx) and Close(). Multiple producers and consumers must be supported. Waiting operations must be cancellable, closing must wake waiters, and existing items must be drainable.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-02 — Worker Pool

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Extend the single-worker shutdown exercise to a bounded multi-worker executor.

**Requirements:** Implement a pool of N workers with Submit(ctx, job) and Close(). Jobs enter a bounded queue and are executed exactly once if accepted. Limit simultaneous execution to N and drain accepted work on shutdown. Define how submissions after close are rejected.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-07 — Concurrent HTTP Fetcher

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Apply bounded parallelism and ordered collection to real HTTP I/O.

**Requirements:** Implement FetchAll(ctx, urls, limit) using HTTP GET. Limit in-flight requests, return status or error for each URL in input order, close response bodies, and propagate cancellation. One request failure must not stop unrelated requests.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-01 — Batch Processor

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Combine count-based and age-based flush triggers and concurrent admission.

**Requirements:** Implement a thread-safe metrics ingestion client with Add(Event) and Close(). Invoke sendBatch([]Event) when N events accumulate or T elapses since the first event in the current batch, whichever comes first. Do not send empty batches. Support concurrent producers and flush accepted events on shutdown. Define admission and callback behavior.

- [ ] Completed
- [x] Needs repetition
- [ ] Mastered
- **Status:** Failed (interview attempt; self-assessed)
- **Attempts:** 1
- **Review notes:** 2026-12-10: Interview attempt was incomplete: nil channels, missing append, incorrect timer initialization, unsynchronized timer access, missing flush/callback. Actual interviewer outcome unknown. Repeat independently.

### CC-05 — Token Bucket Rate Limiter

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Time-based replenishment, burst allowance and cancellable waiting.

**Requirements:** Implement a concurrent rate limiter with Allow() and Wait(ctx). Support a configurable token refill rate and burst capacity. Never exceed the configured bucket capacity; waiting calls must support cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-04 — Singleflight

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Share a single in-flight computation among multiple independent callers.

**Requirements:** Implement Do(ctx,key,fn) to coalesce concurrent calls for the same key into one computation. Share the result or error among waiting callers, allow different keys to execute concurrently, and allow waiters to cancel independently. Completed computations must not be cached indefinitely.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-15 — Error Group

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Extend fixed-task error propagation to dynamic bounded submissions.

**Requirements:** Implement a group with Go(func(context.Context) error), Wait() and a configurable concurrency limit. The first non-nil error cancels the group; Wait returns after all accepted functions exit. Define submission behavior after Wait begins.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Stage C2 — Combining patterns and production constraints

CC-21 → CC-24 → CC-27 → CC-26 → CC-23 → CC-29 → CC-13 → CC-10 → CC-17 → CC-16 → CC-20 → CC-30 → CC-19 → CC-18 → CC-08 → CC-33

### CC-21 — Sharded Concurrent Map

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Reduce contention by partitioning shared state; atomic per-key updates.

**Requirements:** Implement a concurrent key-value map partitioned across configurable shards. Provide Get, Set, Delete and an atomic Update(key,fn). Operations on unrelated shards should proceed independently; document the consistency of any aggregate operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-24 — Cache Stampede Prevention

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Combine TTL cache and Singleflight without caching failures.

**Requirements:** Implement a cache with expiration and GetOrLoad(ctx,key,loader). Concurrent misses for one key must share one load; unrelated keys may load concurrently. Do not cache failures; support waiter cancellation and expiry.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-27 — Batch Processor with Backpressure

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Bound total outstanding events, including in-flight batches.

**Requirements:** Implement batching by size or age with an explicit maximum number of outstanding events, including queued and in-flight work. Slow sends must not cause unbounded memory growth. Provide cancellable submission and define whether shutdown drains or rejects remaining work.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-26 — Batch Processor with Retry

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Retry a stable batch with explicit delivery and terminal error semantics.

**Requirements:** Build a bounded batch ingestion client that flushes by count or age and retries failed sends with capped backoff. Preserve batch contents across retries; define ordering, terminal failure reporting, cancellation and shutdown behavior. State delivery guarantees when a remote request outcome is uncertain.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-23 — Async Logger

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Combine async bounded admission with writer error handling and flushing.

**Requirements:** Implement a concurrent logger that writes messages to an io.Writer from a background worker. Bound the queue, define overload behavior, batch writes where practical, surface writer errors and flush accepted messages on Close.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-29 — Worker Pool with Per-Task Timeout

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Add independent task deadlines to the worker pool.

**Requirements:** Implement a bounded pool executing context-aware jobs with individual deadlines. Define when each timeout starts, report timeout separately from execution error, and cancel queued or running work when the parent context is cancelled.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-13 — Retrying Job Executor

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Combine bounded execution and per-job retry policy.

**Requirements:** Implement an executor for independent jobs that may fail transiently. Limit concurrency, retry each job with capped exponential backoff and a maximum attempt count, report final outcomes, and support cancellation while waiting or executing.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-10 — Parallel Ordered Processing

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Preserve streaming order while bounding outstanding work.

**Requirements:** Implement a streaming Transform(ctx,input,N,fn) with at most N simultaneous transformations and output in original input order. Bound outstanding work even if an early item is slow. Define error handling and terminate on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-17 — Concurrent Processing Pipeline

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Coordinate multiple streaming stages under fatal errors and cancellation.

**Requirements:** Build a streaming pipeline that reads jobs, transforms them using N workers, and writes results to a sink. Use bounded buffers between stages, propagate the first fatal error, cancel all stages, and ensure normal completion drains the pipeline.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-16 — Hedged Request Client

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Launch a delayed backup request rather than racing all requests immediately.

**Requirements:** Implement a client that starts one request and, if it has not succeeded after delay T, starts a request to a second endpoint. Return the first success, cancel the loser, and report failure if both fail. Handle cancellation and ensure no leaked goroutines.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-20 — Circuit Breaker

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Synchronize state transitions across concurrent calls and half-open trials.

**Requirements:** Wrap a concurrent operation with Closed, Open and Half-open states. Open after N consecutive failures, reject calls for T, allow one trial call in Half-open, and transition based on its result. Do not hold a global lock while invoking the operation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-30 — Concurrent Ring Buffer

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Combine ring indexing with a bounded, closeable multi-producer/consumer API.

**Requirements:** Implement a fixed-capacity FIFO ring buffer for multiple producers and consumers. Support nonblocking TryPush and TryPop and cancellable blocking Push and Pop. Preserve ordering, avoid lost wakeups, and support safe closure.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-19 — Connection Pool

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Manage resource checkout, lazy creation and shutdown ownership.

**Requirements:** Implement Acquire(ctx), Release(resource) and Close() for a reusable pool of at most N connections. Create resources lazily, handle creation failures, support waiting callers and ensure idle and returned resources are closed correctly during shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-18 — Background Scheduler

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Manage independent periodic jobs dynamically without overlapping each job.

**Requirements:** Implement a scheduler that registers periodic jobs by ID, supports removal, and executes each job at its configured interval. Do not overlap executions of the same job. Different jobs may run concurrently. Support concurrent registration and graceful shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-08 — Publish / Subscribe

**Priority:** High · **Target time:** 20–35 min

**Learning objective:** Manage concurrent subscriber lifetimes, publication and overload.

**Requirements:** Implement an in-process event bus with Subscribe(topic), Publish(topic,event), Unsubscribe and Close. Support concurrent operations, independent topics, and bounded subscriber buffers. Define slow-subscriber behavior; never send to a closed subscription.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-33 — Periodic Metrics Collector

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Combine periodic rounds, bounded fan-out and source-specific deadlines.

**Requirements:** Collect metrics from multiple context-aware sources on a fixed schedule. Bound concurrent collection, enforce per-source deadlines, report partial failures, prevent overlapping collection rounds, and stop cleanly on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

## Stage C3 — Advanced orchestration, networking and Kubernetes

CC-22 → CC-28 → CC-31 → CC-32 → CC-34 → CC-37 → CC-36 → CC-35 → CC-38 → CC-39 → CC-40 → CC-25

### CC-22 — Priority Worker Pool

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Select queued jobs by priority without preempting active work.

**Requirements:** Implement a bounded worker pool that selects the highest-priority queued job, preserving FIFO order within each priority. Support concurrent submission, cancellation and graceful shutdown. Running jobs need not be preempted.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-28 — Resizable Worker Pool

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Change worker count safely while submissions continue.

**Requirements:** Implement a worker pool supporting Resize(n) at runtime. Increasing size adds workers; decreasing size retires workers without losing accepted jobs. Support concurrent Submit, Resize and Close; define the concurrency guarantee during a resize.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-31 — Delayed Task Queue

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Schedule dynamic deadlines and wake for newly earlier tasks.

**Requirements:** Implement Schedule(id,runAt,task), Cancel(id) and Close(). Dispatch due tasks to a bounded executor, wake promptly when an earlier task is scheduled, and define cancellation of already dispatched tasks. Avoid periodic polling.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-32 — Event Aggregator

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Manage multiple independent aggregation windows and bounded state.

**Requirements:** Aggregate concurrent events by key into time windows. Emit per-key counts and sums when a window expires or reaches a configured limit. Bound active state, define late-event handling, and flush accepted data on shutdown.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-34 — Concurrent Health Checker

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Reject stale results after endpoints are removed or replaced.

**Requirements:** Periodically check a dynamic set of endpoints with a concurrency limit and per-check timeout. Support registration, removal and consistent status snapshots. Removed endpoints must not be resurrected by late check results.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-37 — Heartbeat Monitor

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Track per-client liveness and notify once per state transition.

**Requirements:** Track heartbeats from multiple clients. Mark a client unavailable after T without a heartbeat and notify once per state transition. A new heartbeat restores availability. Handle concurrent updates, removal and shutdown without stale timeout notifications.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-36 — Concurrent Load Balancer

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Select healthy backends under concurrent health and membership changes.

**Requirements:** Implement a round-robin backend selector with concurrent requests and dynamic backend registration, removal and health updates. Skip unhealthy backends and return an explicit error if none are available. Define behavior for selections already in flight.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-35 — TCP Connection Handler

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Apply concurrency limits and deadlines to socket lifetimes.

**Requirements:** Implement a TCP server with a limit on active connections and idle read deadlines. Process newline-delimited messages, close connections on errors, and shut down the listener and active connections without leaking goroutines.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-38 — Kubernetes-style Work Queue

**Priority:** High · **Target time:** 30–45 min

**Learning objective:** Deduplicate work while preserving updates received during processing.

**Requirements:** Implement a keyed work queue with Add(key), Get(ctx), Done(key) and Close(). Deduplicate queued keys, prevent simultaneous processing of the same key, and requeue a key updated during processing. Support multiple workers and define draining behavior.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-39 — Reconciliation Loop

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Combine keyed queue, retry and reconciliation lifecycle.

**Requirements:** Build an in-memory controller that reconciles desired and observed resources using a keyed queue. Coalesce repeated updates, retry transient reconciliation failures with backoff, permit different keys to run concurrently, and stop cleanly on cancellation.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-40 — Resource Watcher

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Provide ordered versioned watch streams and recovery after history loss.

**Requirements:** Implement an in-memory resource store with List() and Watch(fromVersion). Emit ordered versioned change events, support concurrent mutations and subscribers, and provide bounded history. Report when a subscriber must relist rather than silently losing events; support cancellation and closure.

- [ ] Completed
- [ ] Needs repetition
- [ ] Mastered
- **Status:** Not started
- **Attempts:** 0
- **Review notes:** —

### CC-25 — Graceful Shutdown Coordinator

**Priority:** Advanced · **Target time:** 30–45 min

**Learning objective:** Coordinate multiple component lifecycles in dependency order.

**Requirements:** Implement a coordinator for several background components. Stop admission, invoke component shutdown in dependency order, wait for completion and enforce a global deadline. Return shutdown errors and handle concurrent shutdown requests.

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
- 2026-12-11: Reordered remaining exercises by prerequisites and complexity, preserved permanent IDs and all 65 topics, retained BB-01 through BB-12 historical requirements, reconciled actual progress from chat, clarified the scope of future building blocks, and removed implicit review requirements.
