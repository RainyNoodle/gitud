package formatting

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/RainyNoodle/gitud/internal/gitud"
)

type JSONOutput struct {
	Package       string `json:"package"`
	Version       string `json:"version"`
	UpdateVersion string `json:"update_version,omitempty"`
	Type          string `json:"type"`
	HasUpdate     bool   `json:"has_update"`
}
type FullOutput struct {
	ModuleName   string       `json:"module_name"`
	GoVersion    string       `json:"go_version"`
	Dependencies []JSONOutput `json:"dependencies"`
	Summary      struct {
		Total     int `json:"total"`
		Updatable int `json:"updatable"`
	} `json:"summary"`
}

func Format(result *gitud.Output, format string) {
	if result == nil {
		fmt.Println("result is nil")
		return
	}

	switch format {
	case "json":
		formatByJSON(result)
	case "tabular":
		formatByTab(result)
	default:
		fmt.Fprintf(os.Stderr, "Unknown format: %s, using tabular\n", format)
		formatByTab(result)
	}
}

func formatByTab(result *gitud.Output) {
	fmt.Println("Module Name: ", result.ModuleName)
	fmt.Println("Go Version: ", result.GoVersion)
	fmt.Println()

	writer := tabwriter.NewWriter(os.Stdout, 0, 1, 1, ' ', tabwriter.TabIndent)
	_, err := fmt.Fprintln(writer, "Package\tVersion\tUpdate Version\tType")
	if err != nil {
		return
	}

	for _, item := range result.Dependencies {
		if item.Update == nil {
			continue
		}
		updateVersion := item.Update.Version

		indirectStr := "direct"
		if item.Indirect {
			indirectStr = "indirect"
		}

		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n",
			item.Path,
			item.Version,
			updateVersion,
			indirectStr)
	}

	err = writer.Flush()
	if err != nil {
		return
	}
}

func formatByJSON(result *gitud.Output) {
	fullOutput := FullOutput{
		ModuleName:   result.ModuleName,
		GoVersion:    result.GoVersion,
		Dependencies: []JSONOutput{},
	}

	total := len(result.Dependencies)
	updatable := 0

	for _, dep := range result.Dependencies {
		depType := "direct"
		if dep.Indirect {
			depType = "indirect"
		}

		updateVersion := ""
		hasUpdate := false
		if dep.Update != nil {
			updateVersion = dep.Update.Version
			hasUpdate = true
			updatable++
		}

		fullOutput.Dependencies = append(fullOutput.Dependencies, JSONOutput{
			Package:       dep.Path,
			Version:       dep.Version,
			UpdateVersion: updateVersion,
			Type:          depType,
			HasUpdate:     hasUpdate,
		})
	}

	fullOutput.Summary.Total = total
	fullOutput.Summary.Updatable = updatable

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(fullOutput); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		os.Exit(1)
	}
}
