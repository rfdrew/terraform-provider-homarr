package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccBoardSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
resource "homarr_board" "settings" {
  name         = "tfaccsettings"
  column_count = 10
  is_public    = true
}

resource "homarr_board_settings" "settings" {
  board_id      = homarr_board.settings.id
  page_title    = "Infrastructure"
  primary_color = "#fa5252"
  opacity       = 80
  item_radius   = "md"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "page_title", "Infrastructure"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "primary_color", "#fa5252"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "opacity", "80"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "item_radius", "md"),
					// Undeclared attributes are computed from the read-back, so
					// they carry Homarr's defaults rather than staying null.
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "background_image_size", "cover"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "disable_status", "false"),
					// A board created on Homarr 2.13.0 or newer inherits the
					// instance theme, which reads as null; older releases
					// give every board a secondary colour.
					func(st *terraform.State) error {
						if testAccHomarrAtLeast(t, 2, 13, 0) {
							return resource.TestCheckNoResourceAttr("homarr_board_settings.settings", "secondary_color")(st)
						}
						return resource.TestCheckResourceAttrSet("homarr_board_settings.settings", "secondary_color")(st)
					},
				),
			},
			{
				Config: providerConfig + `
resource "homarr_board" "settings" {
  name         = "tfaccsettings"
  column_count = 10
  is_public    = true
}

resource "homarr_board_settings" "settings" {
  board_id      = homarr_board.settings.id
  page_title    = "Infrastructure renamed"
  primary_color = "#fa5252"
  opacity       = 55
  item_radius   = "xl"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "page_title", "Infrastructure renamed"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "opacity", "55"),
					resource.TestCheckResourceAttr("homarr_board_settings.settings", "item_radius", "xl"),
				),
			},
			{
				// Readable since Homarr 2.3.0, so a bare board id now imports
				// cleanly and every attribute verifies against the server.
				ResourceName:      "homarr_board_settings.settings",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccBoardSettingsResource_rejectsFractionalOpacity(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Homarr's API accepts a fractional opacity, but its UI works in
				// whole steps and declares the column an integer, so the provider
				// rejects fractions at plan time rather than reading them back
				// truncated.
				Config: providerConfig + `
resource "homarr_board" "frac" {
  name         = "tfaccfrac"
  column_count = 10
}

resource "homarr_board_settings" "frac" {
  board_id = homarr_board.frac.id
  opacity  = 50.5
}
`,
				ExpectError: regexpMustCompile(`[Ii]nvalid|whole number|integer`),
			},
		},
	})
}

// Homarr 2.13.0 made the theme overrides nullable: "" returns a board to the
// instance theme, which reads back as null and is kept as "".
func TestAccBoardSettingsResource_themeInheritance(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSkipBefore(t, 2, 13, 0) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + testAccThemeBoard(`
  primary_color = "#fa5252"
  item_radius   = "md"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.theme", "primary_color", "#fa5252"),
					resource.TestCheckResourceAttr("data.homarr_board_settings.theme", "item_radius", "md"),
				),
			},
			{
				Config: providerConfig + testAccThemeBoard(`
  primary_color = ""
  item_radius   = ""
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.theme", "primary_color", ""),
					resource.TestCheckResourceAttr("homarr_board_settings.theme", "item_radius", ""),
					resource.TestCheckNoResourceAttr("data.homarr_board_settings.theme", "primary_color"),
					resource.TestCheckNoResourceAttr("data.homarr_board_settings.theme", "item_radius"),
				),
			},
		},
	})
}

// Homarr 2.17.0 added containerOpacity; -1 makes containers follow opacity.
func TestAccBoardSettingsResource_containerOpacity(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSkipBefore(t, 2, 17, 0) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + testAccThemeBoard(`
  opacity           = 90
  container_opacity = 40
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.theme", "container_opacity", "40"),
					resource.TestCheckResourceAttr("data.homarr_board_settings.theme", "container_opacity", "40"),
				),
			},
			{
				Config: providerConfig + testAccThemeBoard(`
  opacity           = 90
  container_opacity = -1
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("homarr_board_settings.theme", "container_opacity", "-1"),
					resource.TestCheckNoResourceAttr("data.homarr_board_settings.theme", "container_opacity"),
				),
			},
		},
	})
}

func testAccThemeBoard(settings string) string {
	return `
resource "homarr_board" "theme" {
  name         = "tfacctheme"
  column_count = 10
}

resource "homarr_board_settings" "theme" {
  board_id = homarr_board.theme.id
` + settings + `}

# depends_on defers the read until the settings are applied.
data "homarr_board_settings" "theme" {
  id         = homarr_board_settings.theme.board_id
  depends_on = [homarr_board_settings.theme]
}
`
}
