package looker

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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
