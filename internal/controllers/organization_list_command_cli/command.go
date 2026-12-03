package organizationlistcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
)

type Command struct {
	lister OrganizationLister
}

func New(lister OrganizationLister) *Command {
	return &Command{lister: lister}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "показать ваши организации и ту, в которой пойдут команды",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.lister.Execute(ctx)
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	for _, o := range result.Organizations {
		mark, note := " ", ""
		if result.Selected != nil && result.Selected.ID == o.ID {
			mark = "*"
		}
		if o.Personal {
			note = " (личная)"
		}
		fmt.Fprintf(out, "%s %s%s\n", mark, o.Name, note)
	}
	switch {
	case result.Selected == nil:
		fmt.Fprintf(out, "\n! Выбранной организации %s среди ваших нет — команды в ней не пройдут. Выберите заново: `stapel org use <имя>`\n", result.Scope.ID)
	case result.Scope.Source == entities.OrganizationFromEnv:
		fmt.Fprintln(out, "\n* задана переменной STAPEL_ORGANIZATION_ID — она важнее `stapel org use`")
	}
	return nil
}
