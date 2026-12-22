# The user the provider's API key belongs to.
data "homarr_user_sign_in" "me" {}

# Another user needs an admin key. Check that an OIDC user's groups were
# synced from the identity provider.
data "homarr_user" "jdoe" {
  username      = "jdoe"
  provider_name = "oidc"
}

data "homarr_user_sign_in" "jdoe" {
  user_id = data.homarr_user.jdoe.id
}

check "jdoe_is_an_operator" {
  assert {
    condition     = contains(data.homarr_user_sign_in.jdoe.groups[*].name, "operators")
    error_message = "jdoe (OIDC subject ${coalesce(data.homarr_user_sign_in.jdoe.subject, "none")}) is not in the operators group."
  }
}
