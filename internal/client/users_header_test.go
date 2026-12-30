package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// widgetItem is a widget placed in the header, as Homarr 2.14.0 and newer
// report it.
const widgetItem = `{"type":"widget","id":"w1","kind":"clock","options":{"is24HourFormat":true},` +
	`"integrationIds":[],"advancedOptions":{"customCssClasses":[]},"size":{"width":2,"height":2}}`

// storedHeaderV4 is a format 4 header holding a widget.
const storedHeaderV4 = `{"userId":"u1","headerPreferences":{"version":4,"visible":true,"searchDisplay":"input",` +
	`"logoDisplay":"logoAndText","tabsDisplay":"wide","zones":{"left":[{"type":"builtin","id":"logo"}],` +
	`"center":[],"right":[` + widgetItem + `,{"type":"builtin","id":"boardTabs"},{"type":"builtin","id":"user"}]}}}`

// A widget is kept whole as Homarr reported it, so that writing the header back
// sends its configuration unchanged.
func TestHeaderWidgetItemsRoundTripVerbatim(t *testing.T) {
	var prefs UserPreferences
	if err := json.Unmarshal([]byte(storedHeaderV4), &prefs); err != nil {
		t.Fatal(err)
	}
	h := prefs.HeaderPreferences
	if h.Version != 4 || h.TabsDisplay != "wide" {
		t.Fatalf("version = %d, tabsDisplay = %q; want 4 and wide", h.Version, h.TabsDisplay)
	}
	widget := h.Zones.Right[0]
	if widget.Type != HeaderItemWidget || widget.ID != "w1" || widget.Key() != "widget:w1" {
		t.Fatalf("widget item = %+v", widget)
	}

	raw, err := json.Marshal(h.Zones.Right)
	if err != nil {
		t.Fatal(err)
	}
	want := `[` + widgetItem + `,{"type":"builtin","id":"boardTabs"},{"type":"builtin","id":"user"}]`
	if string(raw) != want {
		t.Fatalf("encoded zone =\n%s\nwant\n%s", raw, want)
	}
}

// A widget referenced by id alone is completed from the stored header, and no
// version is sent, so Homarr keeps the stored format.
func TestUpdateUserPreferencesResolvesHeaderWidgets(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/info", 200, `{"version":"2.17.1"}`)
	fake.reply("GET /api/users/preferences", 200, storedHeaderV4)
	fake.reply("PATCH /api/users/preferences", 200, storedHeaderV4)
	c := fake.client(t)

	header := HeaderPreferences{
		Visible: true, SearchDisplay: "icon", LogoDisplay: "logo", TabsDisplay: "indicator",
		Zones: HeaderZones{
			Left:  []HeaderItem{{Type: HeaderItemWidget, ID: "w1"}},
			Right: []HeaderItem{{Type: HeaderItemBuiltin, ID: "user"}},
		},
	}
	if _, err := c.UpdateUserPreferences(context.Background(), "u1", UserPreferencesPatch{"headerPreferences": header}); err != nil {
		t.Fatal(err)
	}

	sent := fake.body(t, "PATCH /api/users/preferences")["headerPreferences"].(map[string]any)
	if _, ok := sent["version"]; ok {
		t.Errorf("sent a version: %v", sent)
	}
	if sent["tabsDisplay"] != "indicator" {
		t.Errorf("tabsDisplay = %v, want indicator", sent["tabsDisplay"])
	}
	left := sent["zones"].(map[string]any)["left"].([]any)
	widget := left[0].(map[string]any)
	if widget["kind"] != "clock" || widget["options"].(map[string]any)["is24HourFormat"] != true {
		t.Errorf("widget sent as %v, want the stored configuration", widget)
	}
}

func TestUpdateUserPreferencesRefusesAnUnknownHeaderWidget(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/info", 200, `{"version":"2.17.1"}`)
	fake.reply("GET /api/users/preferences", 200, storedHeaderV4)
	c := fake.client(t)

	header := HeaderPreferences{Visible: true, SearchDisplay: "input", LogoDisplay: "logo", Zones: HeaderZones{
		Right: []HeaderItem{{Type: HeaderItemWidget, ID: "gone"}, {Type: HeaderItemBuiltin, ID: "user"}},
	}}
	_, err := c.UpdateUserPreferences(context.Background(), "u1", UserPreferencesPatch{"headerPreferences": header})
	if err == nil || !strings.Contains(err.Error(), "widget gone") {
		t.Fatalf("err = %v, want the unknown widget named", err)
	}
	if fake.called("PATCH /api/users/preferences") {
		t.Fatal("sent the header although a widget could not be resolved")
	}
}

// Header format 4 features are refused up front on a Homarr that predates it,
// while a format 3 layout is sent as before.
func TestUpdateUserPreferencesGatesHeaderFormat4(t *testing.T) {
	for name, tc := range map[string]struct {
		header  HeaderPreferences
		refused bool
	}{
		"tabs display": {HeaderPreferences{TabsDisplay: "wide"}, true},
		"board tabs":   {HeaderPreferences{Zones: HeaderZones{Right: []HeaderItem{{Type: HeaderItemBuiltin, ID: "boardTabs"}}}}, true},
		"format 3":     {HeaderPreferences{Zones: HeaderZones{Right: []HeaderItem{{Type: HeaderItemBuiltin, ID: "user"}}}}, false},
	} {
		fake := newFakeHomarr()
		fake.reply("GET /api/info", 200, `{"version":"2.12.0"}`)
		fake.reply("PATCH /api/users/preferences", 200, `{"userId":"u1"}`)
		c := fake.client(t)

		_, err := c.UpdateUserPreferences(context.Background(), "", UserPreferencesPatch{"headerPreferences": tc.header})
		if tc.refused {
			if err == nil || !strings.Contains(err.Error(), "Homarr 2.13.0 or newer") || !strings.Contains(err.Error(), "2.12.0") {
				t.Errorf("%s: err = %v, want a refusal naming 2.13.0 and 2.12.0", name, err)
			}
			if fake.called("PATCH /api/users/preferences") {
				t.Errorf("%s: sent the header to a Homarr that predates format 4", name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if fake.called("GET /api/info") {
			t.Errorf("%s: checked the version for a layout every release accepts", name)
		}
	}
}

// A header write that loses Homarr's compare-and-swap too often is sent once
// more; a patch without a header is not.
func TestUpdateUserPreferencesRetriesAHeaderConflictOnce(t *testing.T) {
	conflict := `{"message":"Header preferences changed too often to update","code":"CONFLICT"}`
	fake := newFakeHomarr()
	calls := 0
	fake.handle("PATCH /api/users/preferences", func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 || calls < 0 {
			w.WriteHeader(409)
			_, _ = io.WriteString(w, conflict)
			return
		}
		_, _ = io.WriteString(w, `{"userId":"u1"}`)
	})
	c := fake.client(t)
	header := HeaderPreferences{Zones: HeaderZones{Right: []HeaderItem{{Type: HeaderItemBuiltin, ID: "user"}}}}
	if _, err := c.UpdateUserPreferences(context.Background(), "u1", UserPreferencesPatch{"headerPreferences": header}); err != nil || calls != 2 {
		t.Fatalf("err = %v after %d calls, want success on the second", err, calls)
	}

	calls = -10 // every call conflicts
	_, err := c.UpdateUserPreferences(context.Background(), "u1", UserPreferencesPatch{"colorScheme": "dark"})
	if !IsConflict(err) || calls != -9 {
		t.Fatalf("err = %v after %d calls, want one conflicting call", err, calls+10)
	}
}
