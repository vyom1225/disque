# Day 3: Reliability Layer (Job States + Retry Logic)

## Goal

Upgrade your system from a simple pipeline to a **reliable task execution system**.

By the end of this phase:

* Jobs have clear states
* Failures are handled
* Retries are automatic

---

## 1. Problem Statement

Right now:

* Jobs are executed once
* If a job fails → it is lost

This is unacceptable in real systems.

We need:

* **State tracking**
* **Retry mechanism**

---

## 2. Job Lifecycle (State Machine)

Define explicit states:

```
CREATED → QUEUED → RUNNING → SUCCESS
                          ↘ FAILED → RETRY → QUEUED
```

### Required States

* `QUEUED` → waiting in queue
* `RUNNING` → picked by worker
* `SUCCESS` → completed
* `FAILED` → execution failed

---

## 3. Update Job Model

Extend your struct:

```go
type Job struct {
    ID         string
    Payload    string
    Status     string
    Retries    int
    MaxRetries int
    CreatedAt  time.Time
}
```

Optional (good to add):

```go
LastError string
UpdatedAt time.Time
```

---

## 4. Execution Flow (Updated)

### Worker flow:

```
1. Pull job from queue
2. Mark as RUNNING
3. Execute job
4. If success → mark SUCCESS
5. If failure → handle retry
```

---

## 5. Retry Logic

### Core rule

```
if Retries < MaxRetries:
    Retries++
    push back to queue
else:
    mark FAILED
```

### Example

```go
if err != nil {
    if job.Retries < job.MaxRetries {
        job.Retries++
        job.Status = "QUEUED"
        jobQueue <- job
    } else {
        job.Status = "FAILED"
    }
}
```

---

## 6. Simulating Failures

You must simulate failures to test your system.

Example:

```go
if rand.Intn(2) == 0 {
    return errors.New("random failure")
}
```

---

## 7. API Enhancements

### Add endpoint

```
GET /jobs/{id}
```

Returns:

* Status
* Retry count

---

## 8. In-Memory Storage (Temporary)

You need a way to track jobs:

```go
var jobStore = map[string]*Job{}
```

* Store jobs when created
* Update status during execution

---

## 9. Key Edge Cases

### 1. Infinite retry loop

* Prevent using `MaxRetries`

### 2. Duplicate execution

* Possible in future (acceptable for now)

### 3. Job mutation

* Always update shared state carefully (use mutex if needed)

---

## 10. Concurrency Concern

Since multiple workers update jobs:

Use:

```go
sync.Mutex
```

To protect:

* jobStore
* job updates

---

## 11. What You Should Observe

When testing:

* Some jobs fail
* Failed jobs retry automatically
* Eventually:

  * succeed OR
  * permanently fail after max retries

Example logs:

```
Job A failed → retry 1
Job A failed → retry 2
Job A succeeded
```

---

## 12. Completion Checklist

You are done if:

* Jobs have states
* Workers update job status
* Failures trigger retries
* Max retry limit works
* You can query job status

---

## 13. What This Unlocks

You now have:

* A **fault-tolerant execution model**
* A foundation for:

  * distributed systems
  * persistent queues
  * real-world job processing

---

## Next Step
