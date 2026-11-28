package contract

import (
	"context"
	"os"
	"testing"
	"time"

	arquivixnfse "github.com/chapzin/arquivix-notas-go"
)

// TestLiveInstance runs the shared two-check contract against a live
// instance: health.live responds ok and companies.list honours limit.
// It skips unless ARQUIVIX_API_KEY and ARQUIVIX_BASE_URL are both set.
func TestLiveInstance(t *testing.T) {
	if os.Getenv("ARQUIVIX_API_KEY") == "" || os.Getenv("ARQUIVIX_BASE_URL") == "" {
		t.Skip("contract test skipped: set ARQUIVIX_API_KEY and ARQUIVIX_BASE_URL to run")
	}

	client := arquivixnfse.NewClient(arquivixnfse.Options{Timeout: 15 * time.Second})
	ctx := context.Background()

	live, err := client.Health.Live(ctx)
	if err != nil {
		t.Fatalf("health.live: %v", err)
	}
	payload, ok := live.(map[string]any)
	if !ok {
		t.Fatalf("health.live: expected object, got %T", live)
	}
	if payload["status"] != "ok" {
		t.Errorf("health.live: expected status ok, got %v", payload["status"])
	}

	_, pagination, err := client.Companies.List(ctx, &arquivixnfse.ListParams{Limit: 1})
	if err != nil {
		t.Fatalf("companies.list: %v", err)
	}
	if pagination.Limit != 1 {
		t.Errorf("companies.list: expected pagination.limit 1, got %d", pagination.Limit)
	}
}
