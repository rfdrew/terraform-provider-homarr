package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

// boardSettingsV217 is a board created on Homarr 2.17: it inherits the instance
// theme, so the three theme overrides are null, and its containers follow
// opacity.
const boardSettingsV217 = `{"id":"b1","name":"b","pageTitle":null,"metaTitle":null,"logoImageUrl":null,` +
	`"faviconImageUrl":null,"backgroundImageUrl":null,"backgroundImageAttachment":"fixed",` +
	`"backgroundImageRepeat":"no-repeat","backgroundImageSize":"cover","primaryColor":null,` +
	`"secondaryColor":null,"opacity":100,"containerOpacity":null,"iconColor":null,"itemRadius":null,` +
	`"customCss":"","disableStatus":false}`

func TestBoardSettingsReadsAnInheritedThemeAsNull(t *testing.T) {
	var read client.BoardSettingsRead
	if err := json.Unmarshal([]byte(boardSettingsV217), &read); err != nil {
		t.Fatal(err)
	}
	var m boardSettingsValues
	m.fromAPI(&read)
	if !m.PrimaryColor.IsNull() || !m.SecondaryColor.IsNull() || !m.ItemRadius.IsNull() || !m.ContainerOpacity.IsNull() {
		t.Fatalf("primary = %v, secondary = %v, radius = %v, container opacity = %v; want all null",
			m.PrimaryColor, m.SecondaryColor, m.ItemRadius, m.ContainerOpacity)
	}

	// "" and -1 are how a configuration asks for those nulls, so they are kept.
	m = boardSettingsValues{
		PrimaryColor:     types.StringValue(""),
		ItemRadius:       types.StringValue(""),
		ContainerOpacity: types.Int64Value(followOpacity),
	}
	m.fromAPI(&read)
	if m.PrimaryColor.ValueString() != "" || m.PrimaryColor.IsNull() || m.ItemRadius.IsNull() ||
		m.ContainerOpacity.ValueInt64() != followOpacity {
		t.Fatalf("primary = %v, radius = %v, container opacity = %v; want the configured values kept",
			m.PrimaryColor, m.ItemRadius, m.ContainerOpacity)
	}
}

func TestBoardSettingsPatchSendsNullsForInheritance(t *testing.T) {
	m := boardSettingsValues{
		PrimaryColor:     types.StringValue(""),
		SecondaryColor:   types.StringValue("#fd7e14"),
		ItemRadius:       types.StringUnknown(),
		ContainerOpacity: types.Int64Value(followOpacity),
		Opacity:          types.Int64Value(80),
	}
	raw, err := json.Marshal(m.toPatch())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"primaryColor":null,"secondaryColor":"#fd7e14","opacity":80,"containerOpacity":null}`
	if string(raw) != want {
		t.Fatalf("patch = %s, want %s", raw, want)
	}

	m = boardSettingsValues{ContainerOpacity: types.Int64Value(0)}
	if raw, _ := json.Marshal(m.toPatch()); string(raw) != `{"containerOpacity":0}` {
		t.Fatalf("patch = %s, want a container opacity of 0 sent", raw)
	}
}

// A null theme override fails validation before 2.13.0, and containerOpacity is
// silently dropped before 2.17.0, so both are refused before anything is sent.
func TestBoardSettingsRefusesWhatAnOlderHomarrCannotStore(t *testing.T) {
	for name, tc := range map[string]struct {
		version string
		values  boardSettingsValues
		want    string
	}{
		"inherit on 2.12":   {"2.12.0", boardSettingsValues{ItemRadius: types.StringValue("")}, "2.13.0"},
		"container on 2.16": {"2.16.0", boardSettingsValues{ContainerOpacity: types.Int64Value(40)}, "2.17.0"},
		"inherit on 2.13":   {"2.13.0", boardSettingsValues{PrimaryColor: types.StringValue("")}, ""},
		"container on 2.17": {"2.17.0", boardSettingsValues{ContainerOpacity: types.Int64Value(40)}, ""},
		"colour on 2.3":     {"2.3.0", boardSettingsValues{PrimaryColor: types.StringValue("#fa5252")}, ""},
	} {
		fake := newFakeHomarr()
		fake.reply("GET /api/info", 200, `{"version":"`+tc.version+`"}`)
		fake.reply("PATCH /api/boards/b1/settings", 200, ``)
		fake.reply("GET /api/boards/b1/settings", 200, boardSettingsV217)
		r := &boardSettingsResource{client: fake.client(t)}

		plan := boardSettingsModel{BoardID: types.StringValue("b1"), boardSettingsValues: tc.values}
		var diags diag.Diagnostics
		err := r.apply(context.Background(), &plan, &diags)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), tc.version) {
			t.Errorf("%s: err = %v, want a refusal naming %s and %s", name, err, tc.want, tc.version)
		}
		if fake.called("PATCH /api/boards/b1/settings") {
			t.Errorf("%s: sent the patch anyway", name)
		}
	}
}
