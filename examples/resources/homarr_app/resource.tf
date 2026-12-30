# A fully specified app tile.
resource "homarr_app" "grafana" {
  name        = "Grafana"
  description = "Metrics and dashboards"
  icon_url    = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@master/svg/grafana.svg"
  href        = "https://grafana.example.com"
  ping_url    = "https://grafana.example.com/api/health"
}

# Only name and icon_url are required.
resource "homarr_app" "docs" {
  name     = "Internal docs"
  icon_url = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@master/svg/bookstack.svg"
  href     = "https://docs.example.com"
}

# On Homarr 2.15.0 and newer, an admin key can link an app to a Docker container
# as "<container name>@<endpoint id>"; Homarr checks that the container exists.
resource "homarr_app" "portainer" {
  name             = "Portainer"
  icon_url         = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@master/svg/portainer.svg"
  href             = "https://portainer.example.com"
  docker_container = "portainer@local"
}

# Apps are frequently driven from a map so the whole catalogue lives in one place.
locals {
  services = {
    portainer = { url = "https://portainer.example.com", icon = "portainer" }
    checkmk   = { url = "https://checkmk.example.com", icon = "checkmk" }
  }
}

resource "homarr_app" "services" {
  for_each = local.services

  name     = each.key
  icon_url = "https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons@master/svg/${each.value.icon}.svg"
  href     = each.value.url
  ping_url = each.value.url
}
