package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/The-LibreTimes/libretimes-cli/internal/api"
	"github.com/The-LibreTimes/libretimes-cli/internal/config"
)

// `lt notes` is the person's own marks across every work, what the Library's
// Notes page shows: your notes, passage comments, suggestions and errata, with
// the work each is on.
//
//	lt notes ls     [filters]            list them, newest first
//	lt notes export [filters] [-o file]  the same, as one Markdown text
//
// Only ever your own: the API reads them as you, and nobody else's mark or tag
// is in the answer. It uses the same public routes as the page.

type noteFilters struct {
	kinds, visibility []string
	work, state       string
	text, tag         string
}

func (f *noteFilters) add(cmd *cobra.Command) {
	cmd.Flags().StringSliceVar(&f.kinds, "kind", nil, "Only these kinds: note, comment, suggestion, erratum (repeat or comma-separate).")
	cmd.Flags().StringVar(&f.work, "work", "", "Only your marks on this work (id, DOI, arXiv id or URL).")
	cmd.Flags().StringVar(&f.state, "state", "", "Only open or resolved threads.")
	cmd.Flags().StringSliceVar(&f.visibility, "visibility", nil, "Only marks with these readers: private, authors, public.")
	cmd.Flags().StringVar(&f.text, "query", "", "Only marks whose text, or the passage they quote, contains this.")
	cmd.Flags().StringVar(&f.tag, "tag", "", "Only marks you tagged with this.")
}

func (f *noteFilters) query(cmd *cobra.Command, e *env) (api.NoteQuery, *api.Client, error) {
	for _, k := range f.kinds {
		if !contains(annotationKinds, k) {
			return api.NoteQuery{}, nil, fail(ExitBadArguments, "--kind %q: one of %s", k, strings.Join(annotationKinds, ", "))
		}
	}
	if f.state != "" && f.state != "open" && f.state != "resolved" {
		return api.NoteQuery{}, nil, fail(ExitBadArguments, "--state %q: open or resolved", f.state)
	}
	for _, v := range f.visibility {
		if !contains([]string{"private", "authors", "public"}, v) {
			return api.NoteQuery{}, nil, fail(ExitBadArguments, "--visibility %q: one of private, authors, public", v)
		}
	}
	client, _, err := e.client(cmd.Context(), true, config.ProductLibreTimes)
	if err != nil {
		return api.NoteQuery{}, nil, err
	}
	q := api.NoteQuery{Kinds: f.kinds, State: f.state, Visibility: f.visibility, Text: f.text, Tag: f.tag}
	if f.work != "" {
		if q.WorkID, err = resolveWork(cmd.Context(), client, f.work); err != nil {
			return api.NoteQuery{}, nil, err
		}
	}
	return q, client, nil
}

func newNotesCommand(e *env) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notes",
		Short: "Your own notes across every work, listed or exported as Markdown",
		Long: "Your own notes, passage comments, suggested edits and errata across every work, " +
			"as the Library's Notes page shows them. Sign in first (`lt auth login`).",
	}
	cmd.AddCommand(newNotesLsCommand(e), newNotesExportCommand(e))
	return cmd
}

func newNotesLsCommand(e *env) *cobra.Command {
	var f noteFilters
	var limit int
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List your own marks, newest first",
		Long: "List your own marks across every work, newest first. Without --kind it lists " +
			"your notes; pass --kind to include comments, suggestions and errata.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			q, client, err := f.query(cmd, e)
			if err != nil {
				return err
			}
			items, total, err := client.ListMyNotes(cmd.Context(), q, limit)
			if err != nil {
				return err
			}
			return e.emit(items, func(w io.Writer) {
				printMyNotes(w, items)
				if total > len(items) {
					fmt.Fprintf(w, "… %d of %d (raise --limit, or narrow with a filter)\n", len(items), total)
				}
			})
		},
	}
	f.add(cmd)
	cmd.Flags().IntVar(&limit, "limit", 50, "At most this many (1-100).")
	return cmd
}

func newNotesExportCommand(e *env) *cobra.Command {
	var f noteFilters
	var out string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Your own marks as one Markdown text",
		Long: "Your own marks as one Markdown text, the file the Notes page's Export gives: per work " +
			"its title and link, then each mark as the passage it quotes, what you wrote, a line " +
			"saying what it is, and a link that opens the work at that passage. All four kinds " +
			"unless --kind narrows it. At most 2000 marks; the text says when it is cut. " +
			"Printed to stdout, or written to --output.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			q, client, err := f.query(cmd, e)
			if err != nil {
				return err
			}
			text, err := client.ExportMyNotes(cmd.Context(), q)
			if err != nil {
				return err
			}
			if out != "" {
				if err := os.WriteFile(out, []byte(text), 0o600); err != nil {
					return fail(ExitBadArguments, "writing %s: %v", out, err)
				}
				e.info("wrote %s", out)
				return e.emit(map[string]any{"path": out, "bytes": len(text)}, func(io.Writer) {})
			}
			if e.jsonOut {
				return e.emit(map[string]any{"format": "markdown", "text": text}, nil)
			}
			_, err = io.WriteString(e.out, text)
			return err
		},
	}
	f.add(cmd)
	cmd.Flags().StringVarP(&out, "output", "o", "", "Write the Markdown to this file instead of stdout.")
	return cmd
}

func printMyNotes(w io.Writer, items []api.MyNote) {
	if len(items) == 0 {
		fmt.Fprintln(w, "no notes")
		return
	}
	for _, n := range items {
		title := "a work you can no longer open"
		if n.Work != nil && n.Work.Title != "" {
			title = n.Work.Title
		}
		head := n.Kind + " · " + n.Visibility
		if n.ResolvedAt != "" {
			head += " · resolved"
		}
		for _, t := range n.Tags {
			head += " · #" + strings.ReplaceAll(t, " ", "-")
		}
		fmt.Fprintf(w, "%s  %s\n  in: %s\n", n.ID, head, oneLine(title, 80))
		if n.Anchor != nil {
			fmt.Fprintf(w, "  on: %q\n", oneLine(n.Anchor.Quote.Exact, 120))
		}
		if n.Body != "" {
			fmt.Fprintf(w, "  %s\n", oneLine(n.Body, 200))
		}
	}
}
