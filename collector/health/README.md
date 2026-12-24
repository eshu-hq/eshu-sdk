# collector/health

The collector health monitor, generic over each collector's resource-bounds
type.

```go
type ResourceUse struct{ MaxResultBytes int `json:"max_result_bytes"` }

monitor := health.NewMonitor(ResourceUse{MaxResultBytes: limit})
monitor.ObserveSuccess(digest, time.Now().UTC()) // or ObserveFailure(class)
snapshot, resource := monitor.Snapshot()
```

| Method | Behavior |
| --- | --- |
| `ObserveSuccess(digest, at)` | Clears the failure streak and last error, drains one queued retry. |
| `ObserveFailure(reason)` | Counts a failure and records the reason. |
| `ObserveRetryAttempt() error` | Queues one retry; past the bound (default 8) it errors so the caller fails terminal. Replaces the copied `ObserveRetryNevertheless`. |
| `ObserveRetry(reason)` | Counts a failure and queues a retry, saturating at the bound (cloudflare behavior). |
| `SetMaxRetryQueueDepth(n)`, `SetResource(r)` | Configure the bound and the reported resource. |

`Health` JSON is the stderr-line wire shape; `last_success_at` is omitted while
zero. Run `GOWORK=off go test -race ./health` from `collector/`.
