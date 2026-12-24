package api

import (
	"context"
	"net/url"
	"strconv"
)

// The caller's own marks across every work (the Library's Notes page): the
// same routes the page uses, `GET /library/annotations` and
// `GET /library/annotations/export`, read with the caller's own token.

// NoteQuery narrows a person's own marks, as the Notes page's filters do.
type NoteQuery struct {
	Kinds      []string
	WorkID     string
	State      string // open | resolved
	Visibility []string
	Text       string
	Tag        string
}

func (q NoteQuery) values() url.Values {
	v := url.Values{}
	for _, k := range q.Kinds {
		v.Add("kind", k)
	}
	if q.WorkID != "" {
		v.Set("work_id", q.WorkID)
	}
	if q.State != "" {
		v.Set("state", q.State)
	}
	for _, x := range q.Visibility {
		v.Add("visibility", x)
	}
	if q.Text != "" {
		v.Set("q", q.Text)
	}
	if q.Tag != "" {
		v.Set("tag", q.Tag)
	}
	return v
}

// MyNote is one of the caller's marks, with the work it is on.
type MyNote struct {
	Annotation
	EntityID   string   `json:"entity_id"`
	ResolvedAt string   `json:"resolved_at,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Work       *struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	} `json:"work,omitempty"`
}

// ListMyNotes reads one page of the caller's own marks, newest first.
func (c *Client) ListMyNotes(ctx context.Context, q NoteQuery, limit int) ([]MyNote, int, error) {
	v := q.values()
	if len(q.Kinds) == 0 {
		v.Add("kind", "note")
	}
	v.Set("limit", strconv.Itoa(limit))
	var out struct {
		Items []MyNote `json:"items"`
		Total int      `json:"total"`
	}
	if err := c.Get(ctx, "/library/annotations", v, &out); err != nil {
		return nil, 0, err
	}
	return out.Items, out.Total, nil
}

// ExportMyNotes returns the caller's own marks as one Markdown text, built by
// the API: per work its title and link, then each mark with a link to its
// passage. All four kinds unless narrowed.
func (c *Client) ExportMyNotes(ctx context.Context, q NoteQuery) (string, error) {
	var text string
	if err := c.Get(ctx, "/library/annotations/export", q.values(), &text); err != nil {
		return "", err
	}
	return text, nil
}
