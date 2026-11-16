// Package omnesight provides the official Go SDK for Omnesight's
// Enterprise Operational Intelligence & Autonomous Reconciliation platform.
//
// Zero external dependencies — uses only the Go standard library.
//
// # Quick Start
//
//	client := omnesight.NewClient("your-api-key")
//
//	// Or use sandbox mode for offline development:
//	client := omnesight.NewClient("sandbox", omnesight.WithSandbox(true))
//
//	result, err := client.Hackmalim.RunEngine(ctx, &omnesight.EngineRequest{
//	    EngineType: "forecast",
//	    ModelID:    "arima-v2",
//	    InputData:  map[string]any{"series": []float64{1, 2, 3}},
//	})
package omnesight

const (
	// Version is the current SDK version.
	Version = "1.2.0"

	// DefaultBaseURL is the production API endpoint.
	DefaultBaseURL = "https://mlops-api.omnesight.com"

	// SandboxBaseURL is the logical sandbox URL (intercepted locally).
	SandboxBaseURL = "https://sandbox.omnesight.com"

	// UserAgent identifies the SDK in HTTP requests.
	UserAgent = "omnesight-go-sdk/" + Version
)
