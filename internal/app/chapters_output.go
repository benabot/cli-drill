package app

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/charmbracelet/x/ansi"
)

func writeChapters(out io.Writer, chapters []chapter.Chapter, catalogs ...i18n.Catalog) error {
	messages := i18n.Catalog{}
	if len(catalogs) > 0 {
		messages = catalogs[0]
	}
	id, title, total, _ := messages.ChapterColumns()
	if !writerIsTerminal(out) {
		return writeChapterRowsLocalized(out, chapters, messages)
	}
	fd, _ := writerFD(out)
	width, _, err := terminalSize(fd)
	if err != nil || width < 1 {
		width = 80
	}
	if width <= 80 {
		return writeCompactChapters(out, chapters, width, messages)
	}
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintf(table, "%s\t%s\t%s\n", id, title, total); err != nil {
		return err
	}
	if err := writeChapterRowsLocalized(table, chapters, messages); err != nil {
		return err
	}
	return table.Flush()
}

func writeCompactChapters(out io.Writer, chapters []chapter.Chapter, width int, catalogs ...i18n.Catalog) error {
	messages := i18n.Catalog{}
	if len(catalogs) > 0 {
		messages = catalogs[0]
	}
	id, title, total, compact := messages.ChapterColumns()
	rows := [][3]string{{id, title, total}}
	var columns [3]int
	for _, ch := range chapters {
		rows = append(rows, [3]string{ch.ID, ch.Title, strconv.Itoa(len(ch.Items))})
	}
	for _, row := range rows {
		for i, value := range row {
			columns[i] = max(columns[i], ansi.StringWidth(value))
		}
	}
	if columns[0]+columns[1]+columns[2]+4 <= width {
		for _, row := range rows {
			if _, err := fmt.Fprintln(out, padChapterColumn(row[0], columns[0]+2)+padChapterColumn(row[1], columns[1]+2)+row[2]); err != nil {
				return err
			}
		}
		return nil
	}
	if _, err := fmt.Fprintln(out, ansi.Wrap(compact, width, "")); err != nil {
		return err
	}
	for _, row := range rows[1:] {
		header := row[0] + " (" + row[2] + ")"
		if _, err := fmt.Fprintln(out, ansi.Wrap(header, width, "")+"\n"+ansi.Wrap(row[1], width, "")); err != nil {
			return err
		}
	}
	return nil
}

func padChapterColumn(value string, width int) string {
	return value + strings.Repeat(" ", width-ansi.StringWidth(value))
}

// writeChapterRowsLocalized retains the tab-separated redirected format.
func writeChapterRowsLocalized(out io.Writer, chapters []chapter.Chapter, messages i18n.Catalog) error {
	for _, ch := range chapters {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", ch.ID, ch.Title, messages.ExerciseCount(len(ch.Items))); err != nil {
			return err
		}
	}
	return nil
}
