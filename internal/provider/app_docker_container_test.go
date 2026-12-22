package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

func TestAppRequestSendsTheDockerLinkOnlyWhenItChanges(t *testing.T) {
	link := func(s string) types.String { return types.StringValue(s) }
	for name, tc := range map[string]struct {
		planned, prior types.String
		want           string // the dockerContainer member, or "" when left out
	}{
		"unconfigured":          {types.StringNull(), types.StringNull(), ""},
		"kept from state":       {link("web@local"), link("web@local"), ""},
		"set on create":         {link("web@local"), types.StringNull(), `"web@local"`},
		"changed":               {link("db@local"), link("web@local"), `"db@local"`},
		"removed":               {link(""), link("web@local"), `null`},
		"empty on create":       {link(""), types.StringNull(), ""},
		"empty and already off": {link(""), link(""), ""},
		"unknown":               {types.StringUnknown(), link("web@local"), ""},
	} {
		m := appModel{Name: link("a"), IconURL: link("i"), DockerContainer: tc.planned}
		raw, err := json.Marshal(m.toRequest(tc.prior))
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatal(err)
		}
		got, present := body["dockerContainer"]
		switch {
		case tc.want == "" && present:
			t.Errorf("%s: sent dockerContainer %s, want it left out", name, got)
		case tc.want != "" && string(got) != tc.want:
			t.Errorf("%s: dockerContainer = %s, want %s", name, got, tc.want)
		}
	}
}

func TestAppDockerLinkReadsBackKeepingARemovedLinkAsEmpty(t *testing.T) {
	m := appModel{DockerContainer: types.StringValue("")}
	m.fromAPI(&client.App{ID: "a"})
	if m.DockerContainer.IsNull() || m.DockerContainer.ValueString() != "" {
		t.Fatalf("docker_container = %v, want the configured \"\" kept", m.DockerContainer)
	}
}

// Homarr before 2.15.0 strips the unknown dockerContainer key, so a link would
// be silently lost; it is refused before anything is sent.
func TestAppDockerLinkNeedsHomarr215(t *testing.T) {
	for version, refused := range map[string]bool{"2.14.0": true, "2.15.0": false, "custom": false} {
		fake := newFakeHomarr()
		fake.reply("GET /api/info", 200, `{"version":"`+version+`"}`)
		err := checkAppRelease(context.Background(), fake.client(t), client.AppRequest{
			DockerContainer: client.NullableValue("web@local"),
		})
		if refused != (err != nil) {
			t.Errorf("%s: err = %v, want refused = %v", version, err, refused)
		}
		if err != nil && !strings.Contains(err.Error(), "2.15.0") {
			t.Errorf("%s: err = %v, want the release named", version, err)
		}
	}

	fake := newFakeHomarr()
	if err := checkAppRelease(context.Background(), fake.client(t), client.AppRequest{}); err != nil || fake.called("GET /api/info") {
		t.Errorf("err = %v, asked the version = %v; want neither for a request without a link", err, fake.called("GET /api/info"))
	}
}
