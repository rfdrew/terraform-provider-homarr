package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

var (
	_ datasource.DataSource              = &boardSettingsDataSource{}
	_ datasource.DataSourceWithConfigure = &boardSettingsDataSource{}
)

// boardSettingsReadRelease added GET /api/boards/{id}/settings.
var boardSettingsReadRelease = homarrRelease{2, 3, 0}

// NewBoardSettingsDataSource returns the homarr_board_settings data source.
func NewBoardSettingsDataSource() datasource.DataSource { return &boardSettingsDataSource{} }

type boardSettingsDataSource struct {
	client *client.Client
}

func (d *boardSettingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_board_settings"
}

func (d *boardSettingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the appearance and behaviour settings of a Homarr board.\n\n" +
			"~> **Requires Homarr 2.3.0 or newer**, which added `GET /api/boards/{id}/settings`.\n\n" +
			"~> **Needs *modify* access to the board**, not the *view* access that listing boards requires — " +
			"unusual for a data source. A read-only API key (Homarr 2.11.0 and newer) works if its user has " +
			"that access, since this is a read. Homarr answers `404` rather than `403` for a board it will " +
			"not show you, so an insufficient key looks like a missing board.\n\n" +
			"These fields are deliberately absent from `homarr_board` and its data sources, which are built " +
			"on `GET /api/boards` and need only *view*; folding them in there would raise that permission " +
			"floor for every existing configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Identifier of the board to read.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Name of the board, as reported alongside its settings.",
			},
			"page_title": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Title shown in the browser tab for this board.",
			},
			"meta_title": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Value of the page's `<meta>` title, used by link previews.",
			},
			"logo_image_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "URL of the logo shown in the board's header.",
			},
			"favicon_image_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "URL of the board's favicon.",
			},
			"background_image_url": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "URL of the board's background image.",
			},
			"background_image_attachment": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How the background image scrolls, `fixed` or `scroll`.",
			},
			"background_image_repeat": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How the background image repeats.",
			},
			"background_image_size": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "How the background image is scaled, `cover` or `contain`.",
			},
			"primary_color": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Primary accent colour as a six-digit hex value, or `null` when the board " +
					"inherits the instance theme (Homarr 2.13.0 and newer).",
			},
			"secondary_color": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Secondary accent colour as a six-digit hex value, or `null` when the " +
					"board inherits the instance theme (Homarr 2.13.0 and newer).",
			},
			"opacity": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Opacity of board items, from `0` to `100`.",
			},
			"container_opacity": schema.Int64Attribute{
				Computed: true,
				MarkdownDescription: "Opacity of the background and border of containers, from `0` to `100`, " +
					"or `null` while containers follow `opacity`. Always `null` before Homarr 2.17.0, which " +
					"added it.",
			},
			"icon_color": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Icon tint as a six-digit hex value, or null when unset.",
			},
			"item_radius": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Corner radius of board items, or `null` when the board inherits the " +
					"instance theme (Homarr 2.13.0 and newer).",
			},
			"custom_css": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Custom CSS applied to the board. Homarr reports `\"\"` rather than " +
					"null when no CSS is set, because that column is not nullable.",
			},
			"disable_status": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether online-status pings are disabled for items on this board.",
			},
		},
	}
}

func (d *boardSettingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

type boardSettingsDataSourceModel struct {
	ID   types.String `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
	boardSettingsValues
}

func (m *boardSettingsDataSourceModel) fromAPI(settings *client.BoardSettingsRead) {
	m.ID = types.StringValue(settings.ID)
	m.Name = types.StringValue(settings.Name)
	m.boardSettingsValues.fromAPI(settings)
}

func (d *boardSettingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config boardSettingsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := d.client.GetBoardSettings(ctx, config.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			// The same 404 comes back for a missing board, for one the key
			// cannot modify, and — before 2.3.0 — for the route itself.
			older, known, version := homarrPredates(ctx, d.client, boardSettingsReadRelease)
			if older {
				resp.Diagnostics.AddError(
					requiresHomarrSummary(boardSettingsReadRelease),
					requiresHomarrDetail("The homarr_board_settings data source", "GET /api/boards/{id}/settings",
						boardSettingsReadRelease, version),
				)
				return
			}
			detail := "No board with id " + config.ID.ValueString() + " is readable with this API key. Homarr " +
				"answers 404 both for a board that does not exist and for one the key cannot modify, so check " +
				"the id and the key's permissions."
			if !known {
				detail += " If this Homarr predates 2.3.0, the endpoint itself is missing as well."
			}
			resp.Diagnostics.AddError("Homarr board settings not found", detail)
			return
		}
		resp.Diagnostics.AddError("Unable to read Homarr board settings", err.Error())
		return
	}

	config.fromAPI(settings)
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
