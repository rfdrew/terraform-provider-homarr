package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func readUserSignIn(t *testing.T, fake *fakeHomarr, userID types.String) (userSignInDataSourceModel, diag.Diagnostics) {
	t.Helper()
	var got userSignInDataSourceModel
	diags := readDataSourceForTest(t, &userSignInDataSource{client: fake.client(t)},
		&userSignInDataSourceModel{
			UserID:   userID,
			Provider: types.StringNull(),
			Email:    types.StringNull(),
			Subject:  types.StringNull(),
			GroupIDs: types.SetNull(types.StringType),
			Groups:   types.ListNull(types.ObjectType{AttrTypes: userGroupAttrTypes}),
		}, &got)
	return got, diags
}

func TestUserSignInReportsProviderSubjectAndGroups(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/users/u1/sign-in-information", 200, `{"provider":"oidc","email":"a@example.com",`+
		`"subject":"sub-123","homarrGroups":[{"id":"g2","name":"admins"},{"id":"g1","name":"everyone"}]}`)

	got, diags := readUserSignIn(t, fake, types.StringValue("u1"))
	requireNoErrors(t, diags)
	if got.Provider.ValueString() != "oidc" || got.Subject.ValueString() != "sub-123" || got.Email.ValueString() != "a@example.com" {
		t.Fatalf("got %+v", got)
	}
	if len(got.GroupIDs.Elements()) != 2 || len(got.Groups.Elements()) != 2 {
		t.Fatalf("group_ids = %v, groups = %v; want both groups", got.GroupIDs, got.Groups)
	}
	first := got.Groups.Elements()[0].(types.Object).Attributes()
	if first["name"].(types.String).ValueString() != "admins" {
		t.Fatalf("groups = %v, want Homarr's order kept", got.Groups)
	}
}

// Without user_id the data source reads the API key's own user, which any key
// may do.
func TestUserSignInDefaultsToTheAPIKeysUser(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/users/preferences", 200, `{"userId":"me"}`)
	fake.reply("GET /api/users/me/sign-in-information", 200,
		`{"provider":"credentials","email":null,"subject":null,"homarrGroups":[]}`)

	got, diags := readUserSignIn(t, fake, types.StringNull())
	requireNoErrors(t, diags)
	if got.UserID.ValueString() != "me" || !got.Subject.IsNull() || !got.Email.IsNull() {
		t.Fatalf("got %+v", got)
	}
	if got.GroupIDs.IsNull() || len(got.GroupIDs.Elements()) != 0 {
		t.Fatalf("group_ids = %v, want an empty set", got.GroupIDs)
	}
}

func TestUserSignInExplainsRefusalsAndOldReleases(t *testing.T) {
	fake := newFakeHomarr()
	fake.reply("GET /api/users/u1/sign-in-information", 403,
		`{"message":"You are not allowed to view other users details","code":"FORBIDDEN"}`)
	_, diags := readUserSignIn(t, fake, types.StringValue("u1"))
	requireErrorContaining(t, diags, "not an admin")

	fake = newFakeHomarr() // the route is unrouted, so 404
	fake.reply("GET /api/info", 200, `{"version":"2.14.0"}`)
	_, diags = readUserSignIn(t, fake, types.StringValue("u1"))
	requireErrorContaining(t, diags, "Requires Homarr 2.15.0 or newer")

	fake = newFakeHomarr()
	fake.reply("GET /api/info", 200, `{"version":"2.17.1"}`)
	_, diags = readUserSignIn(t, fake, types.StringValue("u1"))
	requireErrorContaining(t, diags, "Homarr user not found")
}

func TestAccUserSignInDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccSkipBefore(t, 2, 15, 0) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
data "homarr_user_sign_in" "me" {}

data "homarr_user_sign_in" "by_id" {
  user_id = data.homarr_user_sign_in.me.user_id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.homarr_user_sign_in.me", "user_id"),
					resource.TestCheckResourceAttr("data.homarr_user_sign_in.me", "provider_name", "credentials"),
					resource.TestCheckNoResourceAttr("data.homarr_user_sign_in.me", "subject"),
					resource.TestCheckResourceAttrSet("data.homarr_user_sign_in.me", "group_ids.#"),
					resource.TestCheckResourceAttrPair(
						"data.homarr_user_sign_in.by_id", "groups.#",
						"data.homarr_user_sign_in.me", "groups.#",
					),
				),
			},
		},
	})
}
