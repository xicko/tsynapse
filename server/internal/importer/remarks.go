package importer

import (
	"fmt"
	"strings"
)

func (r *run) remarks(report *Report) []string {
	remarks := []string{}
	if named := r.matched + len(r.unmatched); named > 0 {
		remarks = append(remarks, fmt.Sprintf("Of the %d devices that tsync names, %d were found on the tailnet.", named, r.matched))
	}
	if len(r.unmatched) > 0 {
		remarks = append(remarks, fmt.Sprintf(
			"Files and notifications of the others keep the old id: %s. If one of them is still in use, name it with --device old=new.",
			strings.Join(r.unmatched, ", ")))
	}
	if r.noSettings {
		remarks = append(remarks,
			"tsync has no stored settings, so those of tsynapse stay. In tsync alerts are off until somebody switches them on, in tsynapse they are on until somebody switches them off.")
	}
	jobs := "Jobs are imported switched off, so that a reminder does not come twice."
	if r.activeJobs > 0 {
		jobs = fmt.Sprintf("%s %d of the jobs in this run are switched on in tsync.", jobs, r.activeJobs)
	}
	return append(remarks,
		fmt.Sprintf("Times without a zone and all schedules were read in the zone %s. Use --time-zone if the computer of tsync used another one.", report.Zone),
		jobs,
		"An item is imported once. What changes in tsync afterwards is not followed, and what you change in tsynapse stays.",
		"The clone rule of tsync is not imported: it holds hashes of package names, and a hash cannot be turned back into a name. Set TSYN_APP_ALIASES on the hub instead.",
		"Not imported, because it has no use here: the runs of old jobs, battery levels, app icons and the port for wake packets.",
	)
}
