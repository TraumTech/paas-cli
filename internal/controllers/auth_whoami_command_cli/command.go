package authwhoamicommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/entities"
	"github.com/TraumTech/paas-cli/internal/usecases"
)

type Command struct {
	whoami CurrentUser
}

func New(whoami CurrentUser) *Command {
	return &Command{whoami: whoami}
}

// CLICommand описывает подкоманду `whoami` для urfave/cli.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:   "whoami",
		Usage:  "показать, под кем выполнен вход",
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	result, err := c.whoami.Execute(ctx)
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	if result.Email == "" && result.UserID != "" {
		fmt.Fprintf(out, "✓ Вы вошли как пользователь %s\n", result.UserID)
	} else {
		fmt.Fprintf(out, "✓ Вы вошли как %s\n", result.Email)
	}
	if !result.OrganizationKnown {
		fmt.Fprintf(out, "! Организация %s: среди ваших её нет — команды в ней не пройдут. Выберите заново: `stapel org use <имя>`\n", result.OrganizationScope.ID)
		return nil
	}
	fmt.Fprintf(out, "  Организация: %s%s\n", result.Organization.Name, organizationNote(result))
	return nil
}

func organizationNote(result *usecases.WhoAmIResult) string {
	switch result.OrganizationScope.Source {
	case entities.OrganizationFromEnv:
		return " (переменная STAPEL_ORGANIZATION_ID)"
	case entities.OrganizationSaved:
		return " (выбрана `stapel org use`)"
	}
	if result.Organization.Personal {
		return " (личная)"
	}
	return ""
}
