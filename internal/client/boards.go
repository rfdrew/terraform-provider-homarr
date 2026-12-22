package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// BoardCreator is the embedded creator object in a board summary.
//
// Homarr 2.4.1 and earlier also send the creator's email, but 2.5.0 drops it
// from this public endpoint, so it is deliberately not decoded.
type BoardCreator struct {
	ID    string  `json:"id"`
	Name  *string `json:"name"`
	Image *string `json:"image"`
}

// BoardSummary mirrors boardSummarySchema, the shape GET /api/boards returns.
//
// Note what is absent: the column count, and every field managed by
// PATCH /api/boards/{id}/settings apart from logoImageUrl. The settings are
// readable separately since Homarr 2.3.0 — see GetBoardSettings — but the
// column count still cannot be read back over REST at all.
type BoardSummary struct {
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	LogoImageURL *string       `json:"logoImageUrl"`
	IsPublic     bool          `json:"isPublic"`
	Creator      *BoardCreator `json:"creator"`
	IsHome       bool          `json:"isHome"`
	IsMobileHome bool          `json:"isMobileHome"`
}

// BoardCreateRequest is the body for POST /api/boards.
type BoardCreateRequest struct {
	Name        string `json:"name"`
	ColumnCount int64  `json:"columnCount"`
	IsPublic    bool   `json:"isPublic"`
}

// BoardCreated is the response of POST /api/boards.
//
// Homarr creates two layouts with every board: a 3-column Mobile layout and a
// Base layout with the requested column count. LayoutID is the Base one, and
// it is the only layout id any REST response contains; nothing reads layouts
// back, and the Mobile layout's id is never returned at all.
type BoardCreated struct {
	BoardID  string `json:"boardId"`
	Name     string `json:"name"`
	LayoutID string `json:"layoutId"`
}

// BoardSettings is the body for PATCH /api/boards/{id}/settings.
//
// Every field is optional (the schema is .partial()), so all are pointers and
// omitted when nil. The read counterpart is BoardSettingsRead, from
// GetBoardSettings; releases before 2.3.0 have no GET for these at all.
//
// PrimaryColor, SecondaryColor and ItemRadius became nullable in Homarr 2.13.0,
// where null makes the board inherit the instance theme; ContainerOpacity
// arrived nullable in 2.17.0, where null makes containers follow Opacity. They
// are Nullable so that a patch can send null as well as leave them out. Older
// releases reject a null for the first three, and silently drop
// containerOpacity, which their schema does not know.
type BoardSettings struct {
	PageTitle                 *string          `json:"pageTitle,omitempty"`
	MetaTitle                 *string          `json:"metaTitle,omitempty"`
	LogoImageURL              *string          `json:"logoImageUrl,omitempty"`
	FaviconImageURL           *string          `json:"faviconImageUrl,omitempty"`
	BackgroundImageURL        *string          `json:"backgroundImageUrl,omitempty"`
	BackgroundImageAttachment *string          `json:"backgroundImageAttachment,omitempty"`
	BackgroundImageRepeat     *string          `json:"backgroundImageRepeat,omitempty"`
	BackgroundImageSize       *string          `json:"backgroundImageSize,omitempty"`
	PrimaryColor              Nullable[string] `json:"primaryColor,omitzero"`
	SecondaryColor            Nullable[string] `json:"secondaryColor,omitzero"`
	Opacity                   *int64           `json:"opacity,omitempty"`
	ContainerOpacity          Nullable[int64]  `json:"containerOpacity,omitzero"`
	IconColor                 *string          `json:"iconColor,omitempty"`
	ItemRadius                Nullable[string] `json:"itemRadius,omitzero"`
	CustomCSS                 *string          `json:"customCss,omitempty"`
	DisableStatus             *bool            `json:"disableStatus,omitempty"`
}

// Nullable is a field of a partial update that is either left out, sent as
// null, or sent as a value. The zero value is left out; mark the field
// `omitzero` for that to happen.
type Nullable[T comparable] struct {
	value     T
	set, null bool
}

// NullableValue is a Nullable that sends v.
func NullableValue[T comparable](v T) Nullable[T] { return Nullable[T]{value: v, set: true} }

// NullableNull is a Nullable that sends null.
func NullableNull[T comparable]() Nullable[T] { return Nullable[T]{set: true, null: true} }

// IsZero reports whether the field is left out.
func (n Nullable[T]) IsZero() bool { return !n.set }

// IsNull reports whether the field is sent as null.
func (n Nullable[T]) IsNull() bool { return n.set && n.null }

// MarshalJSON encodes the value, or null.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.null {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// BoardSettingsRead is the shape returned by GET /api/boards/{id}/settings,
// added in Homarr 2.3.0.
//
// It is the write schema made total: every field PATCH accepts is present, plus
// the board's id and name. Six of the text fields round-trip as null — the
// handler coalesces them to "" but the output schema transforms empty strings
// back to null — while customCss is not nullable, so a board with no custom CSS
// reports "" rather than null.
//
// From Homarr 2.13.0, primaryColor, secondaryColor and itemRadius are null for a
// board that inherits the instance theme, which boards created there do until
// set. containerOpacity, from 2.17.0, is null while containers follow opacity,
// and absent before.
type BoardSettingsRead struct {
	ID                        string   `json:"id"`
	Name                      string   `json:"name"`
	PageTitle                 *string  `json:"pageTitle"`
	MetaTitle                 *string  `json:"metaTitle"`
	LogoImageURL              *string  `json:"logoImageUrl"`
	FaviconImageURL           *string  `json:"faviconImageUrl"`
	BackgroundImageURL        *string  `json:"backgroundImageUrl"`
	BackgroundImageAttachment string   `json:"backgroundImageAttachment"`
	BackgroundImageRepeat     string   `json:"backgroundImageRepeat"`
	BackgroundImageSize       string   `json:"backgroundImageSize"`
	PrimaryColor              *string  `json:"primaryColor"`
	SecondaryColor            *string  `json:"secondaryColor"`
	Opacity                   float64  `json:"opacity"`
	ContainerOpacity          *float64 `json:"containerOpacity"`
	IconColor                 *string  `json:"iconColor"`
	ItemRadius                *string  `json:"itemRadius"`
	CustomCSS                 string   `json:"customCss"`
	DisableStatus             bool     `json:"disableStatus"`
}

// GetBoardSettings reads a board's settings.
//
// Requires modify access to the board, not merely view. Homarr deliberately
// answers 404 for a board that exists but is not visible to the caller, so a
// NotFound here can mean either absent or forbidden.
//
// Requires Homarr 2.3.0 or newer; older releases have no GET for these.
func (c *Client) GetBoardSettings(ctx context.Context, id string) (*BoardSettingsRead, error) {
	var settings BoardSettingsRead
	if err := c.do(ctx, "GET", "/api/boards/"+url.PathEscape(id)+"/settings", nil, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

// ListBoards returns every board visible to the API key.
func (c *Client) ListBoards(ctx context.Context) ([]BoardSummary, error) {
	var boards []BoardSummary
	if err := c.do(ctx, "GET", "/api/boards", nil, &boards); err != nil {
		return nil, err
	}
	return boards, nil
}

// GetBoard finds a board by id.
//
// Homarr has no GET /api/boards/{id}, so this filters the list. A board that is
// absent yields a synthetic 404 so callers can use IsNotFound uniformly.
func (c *Client) GetBoard(ctx context.Context, id string) (*BoardSummary, error) {
	boards, err := c.ListBoards(ctx)
	if err != nil {
		return nil, err
	}
	for i := range boards {
		if boards[i].ID == id {
			return &boards[i], nil
		}
	}
	return nil, &Error{
		StatusCode: 404,
		Code:       "NOT_FOUND",
		Message:    fmt.Sprintf("board %q is not present in GET /api/boards", id),
	}
}

// GetBoardByName finds a board by name, with the same 404 semantics as
// GetBoard. See FindBoardByName for how the name is matched.
func (c *Client) GetBoardByName(ctx context.Context, name string) (*BoardSummary, error) {
	boards, err := c.ListBoards(ctx)
	if err != nil {
		return nil, err
	}
	return FindBoardByName(boards, name)
}

// CreateBoard creates a board and returns its id and base layout id.
//
// Homarr does not check the name itself here, unlike rename and duplicate: an
// exact duplicate trips the database's unique constraint and comes back as
// HTTP 500 (see IsBoardNameConstraintViolation), and a name differing only in
// case is accepted.
func (c *Client) CreateBoard(ctx context.Context, req BoardCreateRequest) (*BoardCreated, error) {
	var out BoardCreated
	if err := c.do(ctx, "POST", "/api/boards", req, &out); err != nil {
		return nil, err
	}
	if out.BoardID == "" {
		return nil, fmt.Errorf("Homarr accepted the board but returned no boardId")
	}
	return &out, nil
}

// RenameBoard changes a board's name. Names must match ^[A-Za-z0-9-_]*$ and be
// unique, compared case-insensitively; violations come back as 400 and 409
// respectively. Requires full access to the board, and Homarr answers 404
// rather than 403 to a caller without it.
func (c *Client) RenameBoard(ctx context.Context, id, name string) error {
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	return c.do(ctx, "PATCH", "/api/boards/"+url.PathEscape(id)+"/name", body, nil)
}

// SetBoardVisibility flips a board between public and private. Homarr refuses
// with 400 to make the instance-wide home board private, and like RenameBoard
// it needs full access and answers 404 without it.
func (c *Client) SetBoardVisibility(ctx context.Context, id string, isPublic bool) error {
	visibility := "private"
	if isPublic {
		visibility = "public"
	}
	body := struct {
		Visibility string `json:"visibility"`
	}{Visibility: visibility}
	return c.do(ctx, "PATCH", "/api/boards/"+url.PathEscape(id)+"/visibility", body, nil)
}

// SetBoardAsHome makes the board the desktop home board of the user behind the
// API key.
//
// This is a set-only operation: Homarr writes users.homeBoardId. The home
// board is a per-user singleton, so this implicitly stops whichever board held
// the flag before from being the home board. Clearing goes through the user
// instead: PATCH /api/users/preferences with an explicit null (see
// UpdateUserPreferences, Homarr 2.3.0 or newer), or PATCH /api/users/changeHome,
// which replaces both slots at once (see SetUserHomeBoards).
func (c *Client) SetBoardAsHome(ctx context.Context, id string) error {
	return c.do(ctx, "PATCH", "/api/boards/"+url.PathEscape(id)+"/home", struct{}{}, nil)
}

// SetBoardAsMobileHome is SetBoardAsHome for the mobile home board.
func (c *Client) SetBoardAsMobileHome(ctx context.Context, id string) error {
	return c.do(ctx, "PATCH", "/api/boards/"+url.PathEscape(id)+"/mobile-home", struct{}{}, nil)
}

// UpdateBoardSettings applies a partial settings patch to a board.
func (c *Client) UpdateBoardSettings(ctx context.Context, id string, settings BoardSettings) error {
	return c.do(ctx, "PATCH", "/api/boards/"+url.PathEscape(id)+"/settings", settings, nil)
}

// DeleteBoard removes a board and everything on it. Like RenameBoard it needs
// full access and answers 404 without it. Homarr does not clear the board from
// the instance-wide board settings, which keep referencing a deleted home board.
func (c *Client) DeleteBoard(ctx context.Context, id string) error {
	return c.do(ctx, "DELETE", "/api/boards/"+url.PathEscape(id), nil, nil)
}
