package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zk-org/zk/internal/cli"
	"github.com/zk-org/zk/internal/core"
	strutil "github.com/zk-org/zk/internal/util/strings"
)

// Todo displays open TODO items (unchecked checkboxes) found in notes.
// Its --tag option applies to the tags written on the line of a TODO, not to
// the tags of the note containing it.
type Todo struct {
	Format  string `short:"f" placeholder:"TEMPLATE" help:"Pretty print using a custom template or a predefined format: short, full, json."`
	NoPager bool   `short:"P" help:"Do not pipe output into a pager."`
	Quiet   bool   `short:"q" help:"Do not print the total number of TODOs found."`
	cli.Filtering
}

func (cmd *Todo) Help() string {
	return "Tag a TODO by writing tags on its line, e.g. `- [ ] Call the bank #work #urgent`. With this command, --tag selects the TODOs carrying the given tags themselves, instead of the notes."
}

func (cmd *Todo) Run(container *cli.Container) error {
	notebook, err := container.CurrentNotebook()
	if err != nil {
		return err
	}

	tagFilters, err := core.ParseTagFilters(cmd.Tag)
	if err != nil {
		return err
	}

	noteFiltering := cmd.Filtering
	noteFiltering.Tag = nil
	findOpts, err := noteFiltering.NewNoteFindOpts(notebook)
	if err != nil {
		return err
	}
	noteLimit := findOpts.Limit
	findOpts.Limit = 0
	findOpts.ExcludeHrefs = append(findOpts.ExcludeHrefs, "ai_tasks")
	findOpts.Match = append(findOpts.Match, `- [ ]`)
	findOpts.MatchStrategy = core.MatchStrategyExact

	notes, err := notebook.FindNotes(findOpts)
	if err != nil {
		return err
	}

	type todoItem struct {
		Path  string
		Title string
		Line  int
		Text  string
	}

	var items []todoItem
	matchingNotes := 0
	for _, note := range notes {
		if noteLimit > 0 && matchingNotes == noteLimit {
			break
		}

		previousCount := len(items)
		lines := strings.Split(note.RawContent, "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "- [ ] ") && trimmed != "- [ ]" {
				continue
			}

			text := strings.TrimPrefix(trimmed, "- [ ] ")
			matches, err := todoMatchesTags(notebook.Parser, text, tagFilters)
			if err != nil {
				return err
			}
			if matches {
				items = append(items, todoItem{
					Path:  note.Path,
					Title: note.Title,
					Line:  i + 1,
					Text:  text,
				})
			}
		}

		if len(items) > previousCount {
			matchingNotes++
		}
	}

	count := len(items)
	if count > 0 {
		err = container.Paginate(cmd.NoPager, func(out io.Writer) error {
			for _, item := range items {
				fmt.Fprintf(out, "[ ] %s\n    %s:%d\n", item.Text, item.Path, item.Line)
			}
			return nil
		})
	}

	if err == nil && !cmd.Quiet {
		fmt.Fprintf(os.Stderr, "\nFound %d %s\n", count, strutil.Pluralize("TODO", count))
	}

	return err
}

func todoMatchesTags(parser core.NoteContentParser, text string, filters []core.TagFilter) (bool, error) {
	if len(filters) == 0 {
		return true, nil
	}

	content, err := parser.ParseNoteContent(text + "\n")
	if err != nil {
		return false, err
	}
	for _, filter := range filters {
		if !filter.Matches(content.Tags) {
			return false, nil
		}
	}
	return true, nil
}
