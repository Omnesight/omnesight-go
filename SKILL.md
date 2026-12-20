---
name: omnesight-go
description: Integrate and verify the Omnesight Go SDK (`github.com/Omnesight/omnesight-go`, Go 1.21+) for Hackmalim scientific engines, Sandalfon decision queries, SCADA/IoT telemetry ingestion, cross-ledger reconciliation, and Supervised Action Protocol (SAP) submissions. Use when writing Go integrations or offline deterministic sandbox tests (`omnesight.WithSandbox(true)`).
---

# Omnesight Go SDK Integration Guide

Use this skill whenever integrating `github.com/Omnesight/omnesight-go` into a Go service or CLI.

## 1. Installation & Requirements

```bash
go get github.com/Omnesight/omnesight-go
```

- Requires **Go 1.21+** and uses **only the Go standard library** (zero external dependencies).
- Always pass an explicit `context.Context` (with timeout or cancellation) to every resource method.

## 2. Offline Deterministic Sandbox First

Use `omnesight.WithSandbox(true)` for unit tests and local integration checks with zero network calls:

```go
package main

import (
	"context"
	"fmt"

	omnesight "github.com/Omnesight/omnesight-go"
)

func main() {
	client := omnesight.NewClient("sandbox", omnesight.WithSandbox(true))
	ctx := context.Background()

	result, _ := client.Hackmalim.RunEngine(ctx, &omnesight.EngineRequest{
		EngineType: "forecast",
		ModelID:    "arima-v2",
		InputData:  map[string]any{"series": []float64{1, 2, 3}},
	})
	fmt.Println(result.Status)

	discrepancies, _ := client.Reconciliation.ScanDiscrepancies(ctx, &omnesight.ReconciliationRequest{
		SourceLedger: "sap-gl",
		TargetLedger: "t24-core",
	})
	fmt.Println(discrepancies[0].Currency)
}
```

## 3. Production Client Options & Resources

```go
client := omnesight.NewClient(
	apiKey,
	omnesight.WithBaseURL(baseURL), // Sovereign VPC or gateway endpoint
	omnesight.WithMaxRetries(5),
	omnesight.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
)
```

Available resources on `*omnesight.Client` (PascalCase exported fields):
- `client.Hackmalim.RunEngine` / `ListEngines` / `GetEngine`
- `client.Sandalfon.Query`
- `client.Telemetry.IngestStream` / `Query`
- `client.Reconciliation.ScanDiscrepancies` / `GetStatus`
- `client.Actions.Submit` / `GetStatus`

## 4. Typed Error Handling & Pitfalls

Handle concrete pointer error types (`*omnesight.PolicyViolationError`, etc.) rather than string matching:

```go
if err != nil {
	switch e := err.(type) {
	case *omnesight.AuthenticationError:
		// 401/403: verify API key
	case *omnesight.PolicyViolationError:
		// 422: SAP governance or schema rejection — do NOT retry blindly
		log.Printf("Blocked by governance: %s", e.Message)
	case *omnesight.RateLimitError:
		log.Printf("Retry after %.0fs", e.RetryAfter)
	case *omnesight.NotFoundError, *omnesight.ServerError:
		log.Printf("API error: %v", e)
	default:
		return err
	}
}
```

- **Method naming difference:** Unlike Python/TS (`client.hackmalim.infer`), Go exposes `client.Hackmalim.RunEngine` and `client.Sandalfon.Query` — check `types.go` before assuming field names.
