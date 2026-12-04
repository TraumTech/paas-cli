// Package initcommandcli — входной адаптер: команда `init` (TRA-586).
// Подключает готовый репозиторий с Dockerfile к платформе из терминала.
package initcommandcli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

const (
	nameFlag = "name"
	portFlag = "port"
	yesFlag  = "yes"
)

type Command struct {
	initializer ServiceInitializer
}

func New(initializer ServiceInitializer) *Command {
	return &Command{initializer: initializer}
}

func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "подключить готовый репозиторий с Dockerfile к платформе",
		Description: "Заводит сервис поверх репозитория текущего каталога и кладёт в рабочую копию\n" +
			"файл сервиса stapel.toml и конвейер сборки. Существующие файлы не меняет;\n" +
			"коммит и пуш остаются за вами.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  nameFlag,
				Usage: "имя сервиса на платформе; по умолчанию имя репозитория",
			},
			&cli.IntFlag{
				Name:  portFlag,
				Usage: "порт, который слушает сервис; по умолчанию EXPOSE из Dockerfile, без него 8080",
			},
			&cli.BoolFlag{
				Name:  yesFlag,
				Usage: "не спрашивать подтверждение (для автоматизации)",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	out := cmd.Root().Writer
	result, err := c.initializer.Execute(ctx, usecases.InitServiceInput{
		Dir:        ".",
		Name:       strings.TrimSpace(cmd.String(nameFlag)),
		ListenPort: int(cmd.Int(portFlag)),
	}, confirmer(cmd.Bool(yesFlag), out, cmd.Root().Reader))
	if err != nil {
		return err
	}
	if result.AlreadyConnected {
		if result.Service.Name != "" {
			fmt.Fprintf(out, "Репозиторий %s уже подключён: сервис %s. Ничего не изменено.\n", result.Plan.Repository, result.Service.Name)
		} else {
			fmt.Fprintf(out, "Репозиторий %s уже подключён к сервису организации. Ничего не изменено.\n", result.Plan.Repository)
		}
		return nil
	}

	fmt.Fprintf(out, "✓ Сервис %s заведён: %s\n", result.Service.Name, result.Service.URL())
	var paths []string
	for _, file := range result.Plan.Files {
		fmt.Fprintf(out, "✓ Создан %s\n", file.Path)
		paths = append(paths, file.Path)
	}
	if len(paths) > 0 {
		fmt.Fprintln(out, "Дальше — закоммитьте и запушьте созданное, конвейер соберёт образ и опубликует сборку на платформе:")
		fmt.Fprintf(out, "  git add %s && git commit -m \"Подключение к Stapel\" && git push\n", strings.Join(paths, " "))
	}
	if result.Plan.PipelineKept {
		fmt.Fprintln(out, "Конвейер сборки не создан — он у вас уже есть. Добавьте в него сборку образа и `stapel builds publish`: https://docs.stapel.sh")
	}
	return nil
}

// confirmer показывает, что появится на платформе и в рабочей копии, и
// спрашивает согласие (AC-1).
func confirmer(skip bool, out io.Writer, in io.Reader) usecases.InitServiceConfirmFunc {
	return func(plan usecases.InitServicePlan) (bool, error) {
		fmt.Fprintf(out, "Репозиторий: %s\n", plan.Repository)
		fmt.Fprintln(out, "Будет создано:")
		fmt.Fprintf(out, "  • сервис %s на платформе\n", plan.Service)
		for _, file := range plan.Files {
			fmt.Fprintf(out, "  • %s — %s\n", file.Path, file.Purpose)
		}
		if plan.ListenPort != 0 {
			origin := "задан флагом --port"
			switch {
			case plan.PortFromDockerfile:
				origin = "из EXPOSE в Dockerfile"
			case plan.ListenPort == 8080:
				origin = "по умолчанию: EXPOSE в Dockerfile нет и --port не задан"
			}
			fmt.Fprintf(out, "Порт сервиса: %d (%s)\n", plan.ListenPort, origin)
		}
		for _, path := range plan.Kept {
			fmt.Fprintf(out, "Уже есть и не меняется: %s\n", path)
		}
		if skip {
			return true, nil
		}
		fmt.Fprint(out, "Создать? [y/N]: ")
		answer, err := bufio.NewReader(in).ReadString('\n')
		if err != nil && answer == "" {
			return false, fmt.Errorf("прочитать ответ: %w", err)
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		return answer == "y" || answer == "yes" || answer == "д" || answer == "да", nil
	}
}
