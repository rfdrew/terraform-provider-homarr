package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/rfdrew/terraform-provider-homarr/internal/client"
)

var (
	_ datasource.DataSource              = &userSignInDataSource{}
	_ datasource.DataSourceWithConfigure = &userSignInDataSource{}
)

// userSignInRelease added GET /api/users/{userId}/sign-in-information.
var userSignInRelease = homarrRelease{2, 15, 0}

// NewUserSignInDataSource returns the homarr_user_sign_in data source.
func NewUserSignInDataSource() datasource.DataSource { return &userSignInDataSource{} }

type userSignInDataSource struct {
	client *client.Client
}

type userSignInDataSourceModel struct {
	UserID   types.String `tfsdk:"user_id"`
	Provider types.String `tfsdk:"provider_name"`
	Email    types.String `tfsdk:"email"`
	Subject  types.String `tfsdk:"subject"`
	GroupIDs types.Set    `tfsdk:"group_ids"`
	Groups   types.List   `tfsdk:"groups"`
}

var userGroupAttrTypes = map[string]attr.Type{
	"id":   types.StringType,
	"name": types.StringType,
}

func (d *userSignInDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_sign_in"
}

func (d *userSignInDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reports how a Homarr user signs in — through credentials, OIDC or LDAP, and as " +
			"which subject at that provider — and the Homarr groups the user belongs to.\n\n" +
			"It is the only way Homarr's REST API reports a user's groups, which `homarr_user` and the user data " +
			"sources cannot, so it suits checking group sync from an identity provider or mapping OIDC subjects " +
			"to Homarr users. It reads `GET /api/users/{userId}/sign-in-information`; nothing is changed.\n\n" +
			"Any API key may read its own user, which is what the data source reads when `user_id` is left out. " +
			"Reading another user needs an admin key.\n\n" +
			"~> **Requires Homarr 2.15.0 or newer**, which added the endpoint.",
		Attributes: map[string]schema.Attribute{
			"user_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "Identifier of the user to read. Leave it out for the user the provider's " +
					"API key belongs to.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"provider_name": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "How the user signs in: `credentials`, `oidc` or `ldap`. It is `oidc` " +
					"whenever an OIDC account is linked to the user, whatever provider created the account.",
			},
			"email": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Email address of the user, or `null` when it has none.",
			},
			"subject": schema.StringAttribute{
				Computed: true,
				MarkdownDescription: "Identifier of the user at its sign-in provider — the OIDC `sub` claim, or " +
					"the LDAP account id — or `null` for a credentials user.",
			},
			"group_ids": schema.SetAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Identifiers of the Homarr groups the user belongs to.",
			},
			"groups": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "The Homarr groups the user belongs to, sorted by name.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Identifier of the group.",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Name of the group.",
						},
					},
				},
			},
		},
	}
}

func (d *userSignInDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func (d *userSignInDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config userSignInDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	userID := config.UserID.ValueString()
	if config.UserID.IsNull() {
		id, err := d.client.CurrentUserID(ctx)
		if err != nil {
			resp.Diagnostics.AddError("Unable to identify the API key's Homarr user", err.Error())
			return
		}
		userID = id
	}

	info, err := d.client.GetUserSignInInformation(ctx, userID)
	if err != nil {
		switch {
		case client.IsNotFound(err):
			if older, _, version := homarrPredates(ctx, d.client, userSignInRelease); older {
				resp.Diagnostics.AddError(
					requiresHomarrSummary(userSignInRelease),
					requiresHomarrDetail("The homarr_user_sign_in data source",
						"GET /api/users/{userId}/sign-in-information", userSignInRelease, version),
				)
				return
			}
			resp.Diagnostics.AddAttributeError(path.Root("user_id"), "Homarr user not found",
				"Homarr has no user with id "+userID+". "+err.Error())
		case client.IsForbidden(err):
			resp.Diagnostics.AddAttributeError(path.Root("user_id"), "API key cannot read this Homarr user",
				"The API key is not an admin, so Homarr lets it read the sign-in information of its own user "+
					"only, not "+userID+". Use an admin key, or leave user_id out. "+err.Error())
		default:
			resp.Diagnostics.AddError("Unable to read the Homarr user's sign-in information", err.Error())
		}
		return
	}

	ids := make([]attr.Value, 0, len(info.Groups))
	groups := make([]attr.Value, 0, len(info.Groups))
	for _, g := range info.Groups {
		ids = append(ids, types.StringValue(g.ID))
		groups = append(groups, types.ObjectValueMust(userGroupAttrTypes, map[string]attr.Value{
			"id":   types.StringValue(g.ID),
			"name": types.StringValue(g.Name),
		}))
	}

	state := userSignInDataSourceModel{
		UserID:   types.StringValue(userID),
		Provider: types.StringValue(info.Provider),
		Email:    emailValueOrNull(info.Email),
		Subject:  stringValueOrNull(info.Subject),
		GroupIDs: types.SetValueMust(types.StringType, ids),
		Groups:   types.ListValueMust(types.ObjectType{AttrTypes: userGroupAttrTypes}, groups),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
