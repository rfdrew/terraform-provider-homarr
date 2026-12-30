package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

func TestAppRequestSendsTheDockerLinkOnlyWhenItChanges(t *testing.T) {
	link := func(s string) types.String { return types.StringValue(s) }
	for name, tc := range map[string]struct {
		planned, prior types.String
		want           string // the dockerContainer member, or "" when left out
	}{
		"unconfigured":              {types.StringNull(), types.StringNull(), ""},
		"unconfigured on create":    {types.StringNull(), types.StringUnknown(), ""},
		"kept from state":           {link("web@local"), link("web@local"), ""},
		"set on create":             {link("web@local"), types.StringUnknown(), `"web@local"`},
		"set over a null":           {link("web@local"), types.StringNull(), `"web@local"`},
		"changed":                   {link("db@local"), link("web@local"), `"db@local"`},
		"removed":                   {link(""), link("web@local"), `null`},
		"empty on create":           {link(""), types.StringUnknown(), ""},
		"empty over a masked null":  {link(""), types.StringNull(), `null`},
		"empty and already removed": {link(""), link(""), `null`},
		"unknown":                   {types.StringUnknown(), link("web@local"), ""},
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
		err := checkAppRelease(context.Background(), fake.client(t), &client.AppRequest{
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
	if err := checkAppRelease(context.Background(), fake.client(t), &client.AppRequest{}); err != nil || fake.called("GET /api/info") {
		t.Errorf("err = %v, asked the version = %v; want neither for a request without a link", err, fake.called("GET /api/info"))
	}
}

func TestAppDockerEndpointLengthIsChecked(t *testing.T) {
	for value, bad := range map[string]bool{
		"web@" + strings.Repeat("e", 1024): false,
		"web@" + strings.Repeat("e", 1025): true,
		"":                                 false,
	} {
		resp := &validator.StringResponse{}
		dockerEndpointLengthValidator{}.ValidateString(context.Background(), validator.StringRequest{
			Path: path.Root("docker_container"), ConfigValue: types.StringValue(value),
		}, resp)
		if resp.Diagnostics.HasError() != bad {
			t.Errorf("length %d: error = %v, want %v", len(value), resp.Diagnostics.HasError(), bad)
		}
	}
}

// A key that is not an admin's reads a stored link as null; sending that link
// back succeeds in Homarr, and the masked read-back is explained.
func TestAppUpdateExplainsAMaskedDockerLink(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/info", 200, `{"version":"2.17.1"}`)
	fake.reply("PATCH /api/apps/a1", 200, ``)
	fake.reply("GET /api/apps/a1", 200, `{"id":"a1","name":"a","iconUrl":"i","description":null,"href":null,"pingUrl":null,"dockerContainer":null}`)
	r := &appResource{client: fake.client(t)}
	s := resourceSchema(t, r)

	state := appModel{ID: types.StringValue("a1"), Name: types.StringValue("a"), IconURL: types.StringValue("i"), DockerContainer: types.StringNull()}
	plan := state
	plan.DockerContainer = types.StringValue("web@local")
	resp := resource.UpdateResponse{State: stateOf(t, s, &state)}
	r.Update(context.Background(), resource.UpdateRequest{Plan: planOf(t, s, &plan), State: stateOf(t, s, &state), Config: configOf(t, s, &plan)}, &resp)
	requireErrorContaining(t, resp.Diagnostics, "admin API key")
}

// appDockerFake answers an update of app a1 with the given PATCH reply and
// reads the app back with the given Docker link, as the API key sees it.
func appDockerFake(version string, patchStatus int, patchBody, readLink string) *fakeHomarr {
	fake := newFakeHomarr()
	fake.reply("GET /api/info", 200, `{"version":"`+version+`"}`)
	fake.reply("PATCH /api/apps/a1", patchStatus, patchBody)
	fake.reply("GET /api/apps/a1", 200, `{"id":"a1","name":"a","iconUrl":"i","description":null,"href":null,"pingUrl":null`+readLink+`}`)
	return fake
}

func updateAppDockerLink(t *testing.T, fake *fakeHomarr, prior, planned types.String) (resource.UpdateResponse, resource.UpdateRequest) {
	t.Helper()
	r := &appResource{client: fake.client(t)}
	s := resourceSchema(t, r)
	state := appModel{ID: types.StringValue("a1"), Name: types.StringValue("a"), IconURL: types.StringValue("i"), DockerContainer: prior}
	plan := state
	plan.Name = types.StringValue("renamed")
	plan.DockerContainer = planned
	req := resource.UpdateRequest{Plan: planOf(t, s, &plan), State: stateOf(t, s, &state), Config: configOf(t, s, &plan)}
	resp := resource.UpdateResponse{State: stateOf(t, s, &state)}
	r.Update(context.Background(), req, &resp)
	return resp, req
}

func dockerLinkSent(t *testing.T, fake *fakeHomarr) (json.RawMessage, bool) {
	t.Helper()
	body := fake.body(t, "PATCH /api/apps/a1")
	v, present := body["dockerContainer"]
	if !present {
		return nil, false
	}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw, true
}

// An admin key sees the stored link, so "" sends a null that removes it, and
// the state records "" without an inconsistent result or a later diff.
func TestAppUpdateAdminRemovesTheDockerLink(t *testing.T) {
	fake := appDockerFake("2.17.1", 200, ``, `,"dockerContainer":null`)
	resp, _ := updateAppDockerLink(t, fake, types.StringValue("web@local"), types.StringValue(""))
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	if got, present := dockerLinkSent(t, fake); !present || string(got) != "null" {
		t.Fatalf("dockerContainer sent = %s (present %v), want null", got, present)
	}
	var got appModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &got)...)
	if got.DockerContainer.IsNull() || got.DockerContainer.ValueString() != "" {
		t.Fatalf("docker_container in state = %v, want \"\"", got.DockerContainer)
	}

	// Refreshing keeps "", so the next plan shows no diff.
	got.fromAPI(&client.App{ID: "a1"})
	if got.DockerContainer.IsNull() || got.DockerContainer.ValueString() != "" {
		t.Fatalf("docker_container after refresh = %v, want \"\"", got.DockerContainer)
	}
}

// A key that is not an admin's reads a stored link as null. "" still sends a
// null, which Homarr refuses with 403 because a link exists; the apply fails
// with an explanation rather than recording a removal that did not happen.
func TestAppUpdateExplainsARefusedRemovalOfAMaskedDockerLink(t *testing.T) {
	for name, prior := range map[string]types.String{"null": types.StringNull(), "empty": types.StringValue("")} {
		fake := appDockerFake("2.17.1", 403,
			`{"message":"Docker container linking requires admin permission","code":"FORBIDDEN"}`, `,"dockerContainer":null`)
		resp, _ := updateAppDockerLink(t, fake, prior, types.StringValue(""))
		if got, present := dockerLinkSent(t, fake); !present || string(got) != "null" {
			t.Fatalf("%s: dockerContainer sent = %s (present %v), want null", name, got, present)
		}
		requireErrorContaining(t, resp.Diagnostics, "only an admin may remove it")
		requireErrorContaining(t, resp.Diagnostics, "Docker container linking requires admin permission")
	}
}

// With no link stored, Homarr accepts the null from any key without a check.
func TestAppUpdateNonAdminEmptyDockerLinkWithoutALinkSucceeds(t *testing.T) {
	fake := appDockerFake("2.17.1", 200, ``, `,"dockerContainer":null`)
	resp, _ := updateAppDockerLink(t, fake, types.StringValue(""), types.StringValue(""))
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	if got, present := dockerLinkSent(t, fake); !present || string(got) != "null" {
		t.Fatalf("dockerContainer sent = %s (present %v), want null", got, present)
	}
}

// Leaving docker_container out sends no dockerContainer member, so Homarr keeps
// the stored link, and the version is not even asked for.
func TestAppUpdateWithoutDockerLinkSendsNoField(t *testing.T) {
	fake := appDockerFake("2.17.1", 200, ``, `,"dockerContainer":null`)
	resp, _ := updateAppDockerLink(t, fake, types.StringNull(), types.StringNull())
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	if got, present := dockerLinkSent(t, fake); present {
		t.Fatalf("dockerContainer sent = %s, want it left out", got)
	}
	if fake.called("GET /api/info") {
		t.Error("asked the Homarr version for a request without a link")
	}
}

// Homarr before 2.15.0 has no links: "" is accepted there and the field is not
// sent, and the state keeps "".
func TestAppUpdateEmptyDockerLinkOnOldHomarrSendsNoField(t *testing.T) {
	fake := appDockerFake("2.14.0", 200, ``, ``)
	resp, _ := updateAppDockerLink(t, fake, types.StringValue(""), types.StringValue(""))
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	if got, present := dockerLinkSent(t, fake); present {
		t.Fatalf("dockerContainer sent = %s, want it left out", got)
	}
	var got appModel
	resp.Diagnostics.Append(resp.State.Get(context.Background(), &got)...)
	if got.DockerContainer.IsNull() || got.DockerContainer.ValueString() != "" {
		t.Fatalf("docker_container in state = %v, want \"\"", got.DockerContainer)
	}
}

// A "" left in state by an earlier removal is planned again when docker_container
// is taken out of the configuration. Only the configuration counts: no
// dockerContainer member is sent, so an update by a key that is not an admin's
// still succeeds, and an admin's apply cannot remove a link set in the UI.
func TestAppUpdateUnconfiguredDockerLinkKeptFromStateSendsNoField(t *testing.T) {
	fake := appDockerFake("2.17.1", 200, ``, `,"dockerContainer":null`)
	r := &appResource{client: fake.client(t)}
	s := resourceSchema(t, r)
	state := appModel{ID: types.StringValue("a1"), Name: types.StringValue("a"), IconURL: types.StringValue("i"), DockerContainer: types.StringValue("")}
	plan := state
	plan.Name = types.StringValue("renamed")
	config := plan
	config.ID = types.StringNull()
	config.DockerContainer = types.StringNull()
	resp := resource.UpdateResponse{State: stateOf(t, s, &state)}
	r.Update(context.Background(), resource.UpdateRequest{Plan: planOf(t, s, &plan), State: stateOf(t, s, &state), Config: configOf(t, s, &config)}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("update: %v", resp.Diagnostics)
	}
	if got, present := dockerLinkSent(t, fake); present {
		t.Fatalf("dockerContainer sent = %s, want it left out", got)
	}
	if fake.called("GET /api/info") {
		t.Error("asked the Homarr version for a request without a link")
	}
}

// A 403 that is not Homarr's Docker admin check, such as a key without
// app-modify permission, is not explained as a Docker link problem.
func TestDockerLinkForbiddenDetailMatchesOnlyTheAdminCheck(t *testing.T) {
	fake := appDockerFake("2.17.1", 403, `{"message":"Permission denied","code":"FORBIDDEN"}`, `,"dockerContainer":null`)
	resp, _ := updateAppDockerLink(t, fake, types.StringValue("web@local"), types.StringValue(""))
	if !resp.Diagnostics.HasError() {
		t.Fatal("update succeeded, want the 403 reported")
	}
	for _, d := range resp.Diagnostics.Errors() {
		if strings.Contains(d.Summary(), "admin API key") {
			t.Fatalf("diagnostic %q explains a Docker link problem for an unrelated 403", d.Summary())
		}
	}
}
