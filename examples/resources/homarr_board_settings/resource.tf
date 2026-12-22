resource "homarr_board" "infra" {
  name         = "infra"
  column_count = 12
  is_public    = true
}

# Appearance and behaviour of a board. Declared attributes are enforced; the
# rest are read from Homarr (2.3.0 or newer) and left alone.
resource "homarr_board_settings" "infra" {
  board_id = homarr_board.infra.id

  page_title        = "Infrastructure"
  meta_title        = "Infrastructure — example.com"
  logo_image_url    = "https://example.com/logo.svg"
  favicon_image_url = "https://example.com/favicon.ico"

  background_image_url        = "https://example.com/background.jpg"
  background_image_attachment = "fixed"
  background_image_repeat     = "no-repeat"
  background_image_size       = "cover"

  primary_color   = "#fa5252"
  secondary_color = "#fd7e14"
  opacity         = 80
  item_radius     = "lg"

  # Homarr 2.17.0 and newer: containers at 60% while tiles stay at 80%.
  container_opacity = 60

  disable_status = false

  custom_css = <<-CSS
    .homarr-board {
      letter-spacing: 0.01em;
    }
  CSS
}

resource "homarr_board" "lab" {
  name         = "lab"
  column_count = 12
}

# On Homarr 2.13.0 and newer, "" returns a board to the instance theme.
resource "homarr_board_settings" "lab" {
  board_id        = homarr_board.lab.id
  primary_color   = ""
  secondary_color = ""
  item_radius     = ""
}
