package provider

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

// testAccProtoV6ProviderFactories wires the in-process provider into the
// acceptance test framework.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"homarr": providerserver.NewProtocol6WithError(New("test")()),
}

// testAccPreCheck fails fast when the acceptance environment is incomplete.
//
// Acceptance tests talk to a real Homarr instance and create and destroy real
// objects in it, so they only run when TF_ACC is set. Point HOMARR_URL and
// HOMARR_API_KEY at a throwaway instance, never a production one.
func testAccPreCheck(t *testing.T) {
	t.Helper()
	for _, name := range []string{"HOMARR_URL", "HOMARR_API_KEY"} {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set for acceptance tests", name)
		}
	}
}

// providerConfig relies on HOMARR_URL and HOMARR_API_KEY being present in the
// environment, so no credentials appear in the test configurations.
const providerConfig = `provider "homarr" {}` + "\n"

// testAccSkipBefore skips an acceptance test when the Homarr under test reports
// a release older than major.minor.patch, for a feature that release added. A
// version that cannot be read or parsed, such as the dev canary's, runs the
// test.
func testAccSkipBefore(t *testing.T, major, minor, patch int) {
	t.Helper()
	testAccPreCheck(t)
	if version, atLeast := testAccHomarrVersion(t, major, minor, patch); !atLeast {
		t.Skipf("Homarr %s predates %d.%d.%d", version, major, minor, patch)
	}
}

// testAccHomarrAtLeast reports whether the Homarr under test is release
// major.minor.patch or newer; a version that cannot be read or parsed counts
// as newer.
func testAccHomarrAtLeast(t *testing.T, major, minor, patch int) bool {
	t.Helper()
	_, atLeast := testAccHomarrVersion(t, major, minor, patch)
	return atLeast
}

func testAccHomarrVersion(t *testing.T, major, minor, patch int) (string, bool) {
	t.Helper()
	c, err := client.New(client.Options{
		BaseURL:            os.Getenv("HOMARR_URL"),
		APIKey:             os.Getenv("HOMARR_API_KEY"),
		InsecureSkipVerify: os.Getenv("HOMARR_INSECURE_SKIP_VERIFY") == "true",
	})
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.GetInfo(context.Background())
	if err != nil {
		return "", true
	}
	atLeast, known := info.AtLeast(major, minor, patch)
	return info.Version, atLeast || !known
}
