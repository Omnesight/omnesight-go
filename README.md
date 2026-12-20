# Omnesight Go SDK

The official Go client library for [Omnesight](https://omnesight.com) — Enterprise Operational Intelligence & Autonomous Reconciliation.

[![Go Reference](https://pkg.go.dev/badge/github.com/Omnesight/omnesight-go.svg)](https://pkg.go.dev/github.com/Omnesight/omnesight-go)
[![CI](https://github.com/Omnesight/omnesight-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Omnesight/omnesight-go/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

## Overview

The Omnesight Go SDK provides type-safe access to Omnesight's runtime API with:

- **Hackmalim & Sandalfon**: Scientific engines for forecasting, anomaly detection, and governance decisions
- **SCADA/IoT Telemetry**: Ingest and query industrial telemetry streams from SCADA, sensors, and IoT devices
- **Cross-Ledger Reconciliation**: Detect discrepancies across ERP, core banking (T24, SAP, Dynamics), and financial ledgers
- **Supervised Action Protocol (SAP)**: Submit actions for AI-driven governance review with approval workflows

## Installation

```bash
go get github.com/Omnesight/omnesight-go
```

**Requirements:** Go 1.21+

**Zero external dependencies** — uses only the Go standard library.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    omnesight "github.com/Omnesight/omnesight-go"
)

func main() {
    client := omnesight.NewClient("your-api-key")
    ctx := context.Background()

    // Run a scientific engine
    result, err := client.Hackmalim.RunEngine(ctx, &omnesight.EngineRequest{
        EngineType: "forecast",
        ModelID:    "arima-v2",
        InputData:  map[string]any{"series": []float64{1, 2, 3, 4, 5}},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Engine: %s | Status: %s\n", result.EngineID, result.Status)
}
```

## Zero-Config Sandbox

Test your integration offline with deterministic responses — no API key, no network:

```go
client := omnesight.NewClient("sandbox", omnesight.WithSandbox(true))
ctx := context.Background()

// All calls return deterministic sandbox data
result, _ := client.Hackmalim.RunEngine(ctx, &omnesight.EngineRequest{
    EngineType: "forecast",
    ModelID:    "arima-v2",
    InputData:  map[string]any{"series": []float64{1, 2, 3}},
})
fmt.Println(result.Status) // "completed"

// Telemetry ingestion
resp, _ := client.Telemetry.IngestStream(ctx, []omnesight.TelemetryEvent{
    {EventType: "temperature", Source: "sensor-01", Payload: map[string]any{"value": 72.5}},
})
fmt.Println(resp.Accepted) // 1

// Reconciliation
discrepancies, _ := client.Reconciliation.ScanDiscrepancies(ctx, &omnesight.ReconciliationRequest{
    SourceLedger: "sap-gl",
    TargetLedger: "t24-core",
})
fmt.Println(discrepancies[0].Currency) // "XOF"
```

## Resources

### Hackmalim — Scientific Engines

```go
// Run an engine
result, err := client.Hackmalim.RunEngine(ctx, &omnesight.EngineRequest{...})

// List engines
engines, err := client.Hackmalim.ListEngines(ctx, nil)

// Get engine by ID
engine, err := client.Hackmalim.GetEngine(ctx, "engine-id")
```

### Sandalfon — Decision Engine

```go
result, err := client.Sandalfon.Query(ctx, &omnesight.SandalfonQuery{
    QueryType: "risk_assessment",
    Context:   map[string]any{"transaction_amount": 50000},
})
fmt.Println(result.Decision, result.Confidence)
```

### Telemetry — SCADA / IoT Ingestion

```go
// Ingest events
resp, err := client.Telemetry.IngestStream(ctx, events)

// Query telemetry
records, err := client.Telemetry.Query(ctx, &omnesight.TelemetryQuery{
    Source: "scada-sensor-01",
})
```

### Reconciliation — Cross-Ledger

```go
// Scan for discrepancies
discrepancies, err := client.Reconciliation.ScanDiscrepancies(ctx, &omnesight.ReconciliationRequest{
    SourceLedger: "sap-gl",
    TargetLedger: "t24-core",
})

// Check status
status, err := client.Reconciliation.GetStatus(ctx, "recon-id")
```

### Actions — Supervised Action Protocol

```go
// Submit an action for governance review
result, err := client.Actions.Submit(ctx, &omnesight.ActionRequest{
    ActionType:  "ledger_adjustment",
    Description: "Correct discrepancy",
    Parameters:  map[string]any{"amount": 150.0},
})

// Check action status
status, err := client.Actions.GetStatus(ctx, "action-id")
```

## Error Handling

```go
result, err := client.Hackmalim.RunEngine(ctx, req)
if err != nil {
    switch e := err.(type) {
    case *omnesight.AuthenticationError:
        log.Fatalf("Invalid API key: %s", e.Message)
    case *omnesight.PolicyViolationError:
        log.Fatalf("Blocked by governance: %s", e.Message)
    case *omnesight.RateLimitError:
        log.Printf("Rate limited, retry after %.0fs", e.RetryAfter)
    case *omnesight.NotFoundError:
        log.Printf("Resource not found: %s", e.Message)
    case *omnesight.ServerError:
        log.Printf("Server error: %s", e.Message)
    default:
        log.Fatal(err)
    }
}
```

## Client Options

```go
client := omnesight.NewClient("api-key",
    omnesight.WithBaseURL("https://custom-api.example.com"),
    omnesight.WithSandbox(true),
    omnesight.WithMaxRetries(5),
    omnesight.WithHTTPClient(&http.Client{Timeout: 60 * time.Second}),
)
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and contribution guidelines.

## Security

See [SECURITY.md](SECURITY.md) for reporting vulnerabilities.

## AI Coding Agent Skill (`SKILL.md`)

Integrating with Claude Code, Codex, Cursor, or Antigravity? Load [`SKILL.md`](SKILL.md) directly or install via:

```bash
npx skills add Omnesight/omnesight-go
```

## License

Apache License 2.0 — see [LICENSE](LICENSE) for details.

---

Built by [Omnesight Inc.](https://omnesight.com) — Enterprise Operational Intelligence.
