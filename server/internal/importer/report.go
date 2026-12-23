package importer

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

const (
	kindSettings      = "settings"
	kindDevices       = "device settings"
	kindMuted         = "devices without alerts"
	kindRules         = "block rules"
	kindJobs          = "jobs"
	kindFiles         = "files"
	kindNotifications = "notifications"

	listedIDs = 5
)

type Report struct {
	Applied  bool
	Finished bool
	Zone     string
	Sections []*Section
	Remarks  []string
}

type Section struct {
	Kind     string
	Found    int
	Imported int
	Before   int
	Present  int
	Skipped  []Finding
	Notes    []Finding
	Gone     int
}

type Finding struct {
	Text  string
	Count int
	IDs   []string
}

func (r Report) section(kind string) *Section {
	for _, section := range r.Sections {
		if section.Kind == kind {
			return section
		}
	}
	return &Section{Kind: kind}
}

func (s *Section) SkippedCount() int {
	count := 0
	for _, finding := range s.Skipped {
		count += finding.Count
	}
	return count
}

func (s *Section) copy() *Section {
	draft := *s
	draft.Skipped, draft.Notes = copied(s.Skipped), copied(s.Notes)
	return &draft
}

func copied(findings []Finding) []Finding {
	copies := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		finding.IDs = append([]string{}, finding.IDs...)
		copies = append(copies, finding)
	}
	return copies
}

func noted(findings []Finding, text, id string) []Finding {
	for index := range findings {
		if findings[index].Text != text {
			continue
		}
		findings[index].Count++
		if len(findings[index].IDs) < listedIDs {
			findings[index].IDs = append(findings[index].IDs, id)
		}
		return findings
	}
	return append(findings, Finding{Text: text, Count: 1, IDs: []string{id}})
}

func (r Report) Write(output io.Writer) error {
	text := &strings.Builder{}
	r.writeTable(text)
	for _, section := range r.Sections {
		writeFindings(text, section.Kind+", skipped", section.Skipped)
		writeFindings(text, section.Kind+", worth knowing", section.Notes)
	}
	text.WriteString("\n")
	for _, remark := range r.Remarks {
		fmt.Fprintf(text, "%s\n", remark)
	}
	_, err := io.WriteString(output, text.String())
	return err
}

func (r Report) writeTable(text *strings.Builder) {
	imported := "to import"
	switch {
	case !r.Applied:
		text.WriteString("Nothing was changed. This is what the import would do. Add --apply to do it.\n\n")
	case r.Finished:
		text.WriteString("The import is done.\n\n")
	default:
		text.WriteString("The import stopped before it was done. What it imported stays. Run it again to go on.\n\n")
	}
	if r.Applied {
		imported = "imported now"
	}
	table := tabwriter.NewWriter(text, 0, 0, 3, ' ', tabwriter.AlignRight)
	fmt.Fprintf(table, "\tin tsync\t%s\timported before\talready here\tskipped\t\n", imported)
	for _, section := range r.Sections {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%d\t\n",
			section.Kind, section.Found, section.Imported, section.Before, section.Present, section.SkippedCount())
	}
	_ = table.Flush()
}

func writeFindings(text *strings.Builder, title string, findings []Finding) {
	if len(findings) == 0 {
		return
	}
	fmt.Fprintf(text, "\n%s\n", title)
	for _, finding := range findings {
		fmt.Fprintf(text, "  %d: %s\n     %s", finding.Count, finding.Text, strings.Join(finding.IDs, ", "))
		if more := finding.Count - len(finding.IDs); more > 0 {
			fmt.Fprintf(text, " and %d more", more)
		}
		text.WriteString("\n")
	}
}
