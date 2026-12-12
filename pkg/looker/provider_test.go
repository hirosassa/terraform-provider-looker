package looker

import (
	"context"
	"math"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	testAccProviderFactories map[string]func() (*schema.Provider, error)
	testAccProvider          *schema.Provider
)

func init() {
	testAccProvider = Provider()
	testAccProviderFactories = map[string]func() (*schema.Provider, error){
		"looker": func() (*schema.Provider, error) { return testAccProvider, nil },
	}
}

func TestProvider(t *testing.T) {
	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if err := os.Getenv("LOOKER_API_BASE_URL"); err == "" {
		t.Fatal("LOOKER_API_BASE_URL must be set for acceptance tests")
	}
	if err := os.Getenv("LOOKER_API_CLIENT_ID"); err == "" {
		t.Fatal("LOOKER_API_CLIENT_ID must be set for acceptance tests")
	}
	if err := os.Getenv("LOOKER_API_CLIENT_SECRET"); err == "" {
		t.Fatal("LOOKER_API_CLIENT_SECRET must be set for acceptance tests")
	}
}

func TestProviderConfigure_TimeoutOutOfRange(t *testing.T) {
	for name, timeout := range map[string]int{"negative": -1, "overflow": math.MaxInt32 + 1} {
		t.Run(name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, Provider().Schema, map[string]any{
				"base_url":      "https://looker.example.com",
				"client_id":     "id",
				"client_secret": "secret",
				"timeout":       timeout,
			})

			_, diags := providerConfigure(context.Background(), d)

			require.True(t, diags.HasError())
			assert.Contains(t, diags[0].Summary, "timeout must be between")
		})
	}
}
