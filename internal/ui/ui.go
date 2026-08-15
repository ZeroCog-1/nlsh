package ui

import (
	"fmt"

	"github.com/charmbracelet/huh"
	"github.com/zerocog-1/nlsh/internal/safety"
)

// Decision is what the user chose to do with a suggested command.
type Decision string

const (
	Run    Decision = "run"
	Edit   Decision = "edit"
	Cancel Decision = "cancel"
)

// Prompt asks the user for their natural-language request.
func Prompt() (string, error) {
	var input string
	f := huh.NewInput().
		Title("What do you want to do?").
		Placeholder("e.g. find all .log files older than 7 days and delete them").
		Value(&input)

	form := huh.NewForm(huh.NewGroup(f))
	if err := form.Run(); err != nil {
		return "", err
	}
	return input, nil
}

// ReviewCommand shows the suggested command with risk highlighting and asks
// the user to run, edit, or cancel it.
func ReviewCommand(command, explanation string, risk safety.Risk) (Decision, string, error) {
	riskLabel := riskBadge(risk)

	description := fmt.Sprintf("%s\n\n%s\n\nRisk: %s", command, explanation, riskLabel)

	var choice string
	options := []huh.Option[string]{
		huh.NewOption("Run it", string(Run)),
		huh.NewOption("Edit it first", string(Edit)),
		huh.NewOption("Cancel", string(Cancel)),
	}

	sel := huh.NewSelect[string]().
		Title("Suggested command").
		Description(description).
		Options(options...).
		Value(&choice)

	form := huh.NewForm(huh.NewGroup(sel))
	if err := form.Run(); err != nil {
		return Cancel, command, err
	}

	if Decision(choice) == Edit {
		edited := command
		editField := huh.NewText().
			Title("Edit command").
			Value(&edited)
		editForm := huh.NewForm(huh.NewGroup(editField))
		if err := editForm.Run(); err != nil {
			return Cancel, command, err
		}
		return Edit, edited, nil
	}

	return Decision(choice), command, nil
}

func riskBadge(r safety.Risk) string {
	switch r {
	case safety.RiskHigh:
		return "⚠️  HIGH — this can cause irreversible damage. Review carefully."
	case safety.RiskMedium:
		return "⚡ MEDIUM — this modifies or removes files/state."
	default:
		return "✅ LOW"
	}
}
