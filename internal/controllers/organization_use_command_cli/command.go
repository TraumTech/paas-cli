package organizationusecommandcli

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const personalFlag = "personal"

type Command struct {
	chooser OrganizationChooser
}

func New(chooser OrganizationChooser) *Command {
	return &Command{chooser: chooser}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "use",
		Usage:     "выбрать организацию для следующих команд",
		ArgsUsage: "<имя>",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: personalFlag, Usage: "вернуться в личную организацию"},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	// Имя из нескольких слов можно не брать в кавычки.
	name := strings.Join(cmd.Args().Slice(), " ")
	personal := cmd.Bool(personalFlag)
	if (name == "") == !personal {
		return fmt.Errorf("укажите имя организации или --%s (перечень: `stapel org list`)", personalFlag)
	}
	result, err := c.chooser.Execute(ctx, usecases.UseOrganizationInput{Name: name, Personal: personal})
	if err != nil {
		return err
	}
	out := cmd.Root().Writer
	fmt.Fprintf(out, "✓ Команды пойдут в организации %s\n", result.Organization.Name)
	if result.Overridden {
		fmt.Fprintln(out, "! Задана переменная STAPEL_ORGANIZATION_ID — пока она есть, команды идут по ней, а не по этому выбору")
	}
	return nil
}
