package provider

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

var (
	_ resource.Resource                = &appResource{}
	_ resource.ResourceWithConfigure   = &appResource{}
	_ resource.ResourceWithImportState = &appResource{}
	_ resource.ResourceWithIdentity    = &appResource{}
)

// NewAppResource returns the homarr_app resource.
func NewAppResource() resource.Resource { return &appResource{} }

type appResource struct {
	client *client.Client
}

type appModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	IconURL         types.String `tfsdk:"icon_url"`
	Href            types.String `tfsdk:"href"`
	PingURL         types.String `tfsdk:"ping_url"`
	DockerContainer types.String `tfsdk:"docker_container"`
}

// appDockerContainerRelease added the Docker container link of an app.
var appDockerContainerRelease = homarrRelease{2, 15, 0}

// dockerContainerLinkPattern is linkedDockerContainerSchema in Homarr: a
// container name, which cannot hold "@", then "@" and a non-empty endpoint id,
// which may.
var dockerContainerLinkPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*@.+$`)

func (r *appResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app"
}

// Homarr's appManageSchema trims name, description, icon_url, href and
// ping_url, and stores "" as null for the three optional ones. State is written
// from what Homarr answers, so a value it would rewrite is refused at plan time:
// otherwise the apply fails with "Provider produced inconsistent result" and the
// next refresh shows a diff.
func (r *appResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Homarr app — a bookmark or shortcut to a service, which boards then " +
			"reference from their app tiles.\n\n" +
			"This is the one Homarr entity with a complete REST lifecycle, so it round-trips cleanly: every " +
			"attribute below is read back on refresh and drift is detected.\n\n" +
			"~> **Destroying an app reaches beyond the app.** Homarr unlinks every integration associated with " +
			"it — the integration's app becomes none, and only the Homarr UI can link it again — and app tiles " +
			"on boards that show the app stay in place with a reference to an app that no longer exists. The " +
			"same happens when a change forces the app to be replaced. Deleting an app that is already gone " +
			"succeeds, so destroying one removed outside Terraform is not an error.\n\n" +
			"**Permissions.** Creating an app needs the `app-create` permission, updating one `app-modify-all` " +
			"and destroying one `app-full-all`; each includes the ones before it, and admins have all three. " +
			"Refreshing and importing need none of them, because Homarr lets every signed-in user read every " +
			"app. A key whose user can only create apps therefore fails on the first change or destroy.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Homarr-generated identifier of the app.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "Display name of the app. Between 1 and 64 characters, with no leading or " +
					"trailing whitespace, which Homarr would strip.",
				Validators: []validator.String{
					jsLengthBetweenValidator(1, 64),
					trimmedValidator(),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Optional description shown in the Homarr UI. At most 512 characters, with " +
					"no leading or trailing whitespace. Leave it out, or set it to `null`, for no description; " +
					"`\"\"` is rejected because Homarr stores it as `null`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					jsLengthAtMostValidator(512),
					trimmedValidator(),
				},
			},
			"icon_url": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "URL of the app's icon, with no leading or trailing whitespace. Homarr ships " +
					"a large icon repository; values such as " +
					"`https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@master/svg/grafana.svg` are typical.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					trimmedValidator(),
				},
			},
			"href": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "URL or URI the app tile links to, with no leading or trailing whitespace. " +
					"Anything else is accepted, including schemes written without `//` such as `mailto:`, and " +
					"relative paths — except `javascript:` URIs, in any letter case, which the provider refuses " +
					"as a policy of its own. Homarr itself refused them, and trimmed the value, from 1.74.0 " +
					"until 2.7.0, which stopped doing either. Leave it out, or set it to `null`, for a tile that " +
					"links nowhere; `\"\"` is rejected because Homarr stores it as `null`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					trimmedValidator(),
					appHrefValidator(),
				},
			},
			"ping_url": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "URL Homarr pings to show the app's online status. Must be an absolute " +
					"`http://` or `https://` URL with a host — the scheme in lower case, as Homarr compares it " +
					"case-sensitively — and no leading or trailing whitespace. Leave it out, or set it to `null`, " +
					"to have Homarr ping `href` instead; `\"\"` is rejected because Homarr stores it as `null`.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					trimmedValidator(),
					appPingURLValidator(),
				},
			},
			"docker_container": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "Docker container the app is linked to, as `<container name>@<endpoint " +
					"id>`, which lets Homarr show the container's state and controls with the app. Homarr " +
					"checks that Docker is enabled and that such a container exists when the link is set, so " +
					"a container that does not exist yet fails the apply. Leave it out to keep whatever link " +
					"Homarr has, which may have been set in the UI; set `\"\"` to remove the link, or to make " +
					"sure there is none.\n\n" +
					"~> **Requires Homarr 2.15.0 or newer and an admin API key.** Only an admin may set, change " +
					"or remove a link, and Homarr reports it only to admins: for any other key it reads as " +
					"`null`. With such a key, `\"\"` fails the apply if the app has a link, as Homarr refuses " +
					"to remove it, and succeeds otherwise. Setting a link on an older Homarr fails the apply; " +
					"`\"\"` is accepted there, as it has no links.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.String{
					jsLengthAtMostValidator(1280),
					dockerEndpointLengthValidator{},
					stringvalidator.Any(
						stringvalidator.RegexMatches(dockerContainerLinkPattern,
							"must be <container name>@<endpoint id>, the name starting with a letter or digit "+
								"and holding only letters, digits, _, . and -"),
						stringvalidator.LengthAtMost(0),
					),
				},
			},
		},
	}
}

func (r *appResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = idIdentitySchema("id", "Homarr-generated identifier of the app.")
}

func (r *appResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

// toRequest builds the create/update payload. Homarr requires every field but
// the Docker link to be present — nullable but not optional — so unset
// attributes are sent as explicit nulls rather than omitted.
//
// m.DockerContainer must hold the configured value, not the planned one: the
// attribute is computed and keeps its state value when left out, and a link that
// is not in the configuration must never be sent. Update uses
// withConfiguredDockerLink for this; on create, a link left out is unknown.
//
// prior is the Docker link in state before an update; on create, pass an
// unknown prior, as there is no stored link yet. A link is sent only when it
// changes from prior. Left out, Homarr keeps the stored link, so a link set in
// the UI survives, and a key that is not an admin's never touches it.
//
// "" removes the link, and on update it is always sent as an explicit null,
// even when prior is already null or "": Homarr masks a stored link to null for
// a key that is not an admin's, so such a prior proves nothing. Homarr compares
// the null with the link it actually stores: when there is none it accepts the
// request without any check, and when there is one it refuses a key that is not
// an admin's with 403, which Update reports, instead of the state recording a
// removal that never happened.
func (m *appModel) toRequest(prior types.String) client.AppRequest {
	req := client.AppRequest{
		Name:        m.Name.ValueString(),
		Description: stringPointerOrNil(m.Description),
		IconURL:     m.IconURL.ValueString(),
		Href:        stringPointerOrNil(m.Href),
		PingURL:     stringPointerOrNil(m.PingURL),
	}
	link := m.DockerContainer
	switch {
	case link.IsNull() || link.IsUnknown():
	case link.ValueString() != "":
		if !link.Equal(prior) {
			req.DockerContainer = client.NullableValue(link.ValueString())
		}
	case !prior.IsUnknown():
		req.DockerContainer = client.NullableNull[string]()
	}
	return req
}

// withConfiguredDockerLink returns a copy of m with the Docker link taken from
// the configuration, for toRequest. Left out of the configuration, the planned
// value is the one in state (for example a "" from an earlier removal), which
// must not be sent again: that would ask Homarr to remove a link set in the UI.
func (m appModel) withConfiguredDockerLink(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) appModel {
	var configured types.String
	diags.Append(config.GetAttribute(ctx, path.Root("docker_container"), &configured)...)
	m.DockerContainer = configured
	return m
}

func (m *appModel) fromAPI(app *client.App) {
	m.ID = types.StringValue(app.ID)
	m.Name = types.StringValue(app.Name)
	m.Description = stringValueOrNull(app.Description)
	m.IconURL = types.StringValue(app.IconURL)
	m.Href = stringValueOrNull(app.Href)
	m.PingURL = stringValueOrNull(app.PingURL)
	m.DockerContainer = stringValueOrNullKeepingEmpty(app.DockerContainer, m.DockerContainer)
}

// checkAppRelease refuses a Docker link on a Homarr that predates it, whose
// schema would silently drop the field. A removal is dropped from the request
// there instead, as such a Homarr has no link to remove and no field to send.
// When the version cannot be established the request goes ahead.
func checkAppRelease(ctx context.Context, c *client.Client, req *client.AppRequest) error {
	if req.DockerContainer.IsZero() {
		return nil
	}
	if older, _, version := homarrPredates(ctx, c, appDockerContainerRelease); older {
		if req.DockerContainer.IsNull() {
			req.DockerContainer = client.Nullable[string]{}
			return nil
		}
		return fmt.Errorf("docker_container requires Homarr %s or newer; this Homarr reports version %s",
			appDockerContainerRelease, version)
	}
	return nil
}

// homarrDockerLinkAdminMessage is the 403 message of
// validateAppDockerContainerAsync in Homarr, which tells a refused link apart
// from a key that lacks app-modify permission altogether.
const homarrDockerLinkAdminMessage = "Docker container linking requires admin permission"

// dockerLinkForbiddenDetail explains a 403 to a request that sets or removes
// the Docker link: Homarr lets only admins change it. ok is false for any other
// error, including a read-only key, which the client already explains.
func dockerLinkForbiddenDetail(err error, req client.AppRequest) (detail string, ok bool) {
	if req.DockerContainer.IsZero() || !client.IsForbidden(err) || client.IsReadOnlyCredential(err) ||
		!strings.Contains(err.Error(), homarrDockerLinkAdminMessage) {
		return "", false
	}
	if req.DockerContainer.IsNull() {
		return "docker_container is \"\", so the provider asked Homarr to remove the app's Docker container " +
			"link, and Homarr refused: the app has a link, and only an admin may remove it. Homarr reports the " +
			"link only to admins, so for this API key it reads as null and the plan could not show it. Use an " +
			"admin API key, or remove docker_container from the configuration to leave the link as it is. " +
			"Homarr answered: " + err.Error(), true
	}
	return "Homarr refused to set the app's Docker container link: only an admin may set or change it. Use an " +
		"admin API key, or remove docker_container from the configuration. Homarr answered: " + err.Error(), true
}

func (r *appResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan appModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// On create the planned link is the configured one: left out, it is unknown.
	request := plan.toRequest(types.StringUnknown())
	if err := checkAppRelease(ctx, r.client, &request); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("docker_container"), "Unable to create Homarr app", err.Error())
		return
	}
	created, err := r.client.CreateApp(ctx, request)
	if err != nil {
		if detail, ok := dockerLinkForbiddenDetail(err, request); ok {
			resp.Diagnostics.AddAttributeError(path.Root("docker_container"), "Docker container link needs an admin API key", detail)
			return
		}
		resp.Diagnostics.AddError("Unable to create Homarr app", err.Error())
		return
	}

	plan.fromAPI(created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, "id", created.ID, &resp.Diagnostics)
}

func (r *appResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state appModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Before the lookup, so that a refresh finding the app gone still reports
	// one; see setIdentity.
	setIdentity(ctx, resp.Identity, "id", state.ID.ValueString(), &resp.Diagnostics)

	app, err := r.client.GetApp(ctx, state.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to read Homarr app", err.Error())
		return
	}

	state.fromAPI(app)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *appResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state appModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	sent := plan.withConfiguredDockerLink(ctx, req.Config, &resp.Diagnostics)
	request := sent.toRequest(state.DockerContainer)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := checkAppRelease(ctx, r.client, &request); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("docker_container"), "Unable to update Homarr app", err.Error())
		return
	}
	if err := r.client.UpdateApp(ctx, id, request); err != nil {
		if client.IsNotFound(err) {
			resp.Diagnostics.AddError(
				"Homarr app no longer exists",
				"The app "+id+" was deleted outside of Terraform. Run `terraform apply -refresh-only` to "+
					"reconcile state, then apply again.",
			)
			return
		}
		if detail, ok := dockerLinkForbiddenDetail(err, request); ok {
			resp.Diagnostics.AddAttributeError(path.Root("docker_container"), "Docker container link needs an admin API key", detail)
			return
		}
		resp.Diagnostics.AddError("Unable to update Homarr app", err.Error())
		return
	}

	// PATCH /api/apps/{id} returns no body, so read the app back to record what
	// Homarr stored. The schema refuses the values Homarr would rewrite on the
	// way in — surrounding whitespace, and "" where it stores null — so this
	// matches the plan instead of failing the apply as an inconsistent result.
	app, err := r.client.GetApp(ctx, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Homarr app back after update", err.Error())
		return
	}

	// Homarr reports the Docker link to admins only. A key that is not an
	// admin's can still send the link Homarr already stores, which Homarr
	// accepts without its admin check because nothing changes, but then reads
	// it back as null; say why instead of failing with an inconsistent result.
	if sentLink := request.DockerContainer; !sentLink.IsZero() && !sentLink.IsNull() && app.DockerContainer == nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("docker_container"),
			"Docker container link not visible to this API key",
			"Homarr accepted the app, but reports its Docker container link only to admins, so it reads back as "+
				"null. docker_container needs an admin API key: use one, or remove docker_container from the "+
				"configuration to leave the link as it is.",
		)
		return
	}

	plan.fromAPI(app)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	setIdentity(ctx, resp.Identity, "id", id, &resp.Diagnostics)
}

func (r *appResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state appModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteApp(ctx, state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete Homarr app", err.Error())
	}
}

// ImportState imports an app by id, given either as the import id or, from
// Terraform 1.12, as the identity of an import block.
func (r *appResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, _ := importedID(ctx, req, "id", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	setIdentity(ctx, resp.Identity, "id", id, &resp.Diagnostics)
}

// dockerEndpointLengthValidator enforces the endpointId.length <= 1024 of
// Homarr's linkedDockerContainerSchema on the part after the first "@",
// counted in UTF-16 code units as JavaScript does.
type dockerEndpointLengthValidator struct{}

func (dockerEndpointLengthValidator) Description(_ context.Context) string {
	return "the endpoint id after the first @ must be at most 1024 characters"
}

func (v dockerEndpointLengthValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dockerEndpointLengthValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, endpoint, ok := strings.Cut(req.ConfigValue.ValueString(), "@"); ok && jsLength(endpoint) > 1024 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Docker container link", "In "+req.Path.String()+
			", "+v.Description(ctx)+", as Homarr requires.")
	}
}
