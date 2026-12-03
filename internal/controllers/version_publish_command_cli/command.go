package versionpublishcommandcli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/TraumTech/stapel-cli/internal/usecases"
)

const (
	manifestFlag    = "manifest"
	formFlag        = "form"
	imageFlag       = "image"
	environmentFlag = "environment"
	branchFlag      = "branch"
)

// Версия принадлежит окружению (DEP-08); без флага публикуем в prod, поэтому
// пайплайны до DEP-08 продолжают работать без правок.
const defaultEnvironment = "prod"

// Манифесты по умолчанию ищутся в корне репозитория.
const (
	// Пустой путь — выбор за читателем: файл сервиса, при его отсутствии —
	// переходный protocols.toml (CLI-22).
	defaultManifestPath = ""
	defaultFormPath     = ""
)

type Command struct {
	publisher VersionPublisher
}

func New(publisher VersionPublisher) *Command {
	return &Command{publisher: publisher}
}

// CLICommand описывает подкоманду `publish` для urfave/cli. Имя сервиса берётся из
// манифеста (секция [service]); аргументом приходит только эфемерная ревизия коммита.
func (c *Command) CLICommand() *cli.Command {
	return &cli.Command{
		Name:      "publish",
		Usage:     "зафиксировать версию сервиса по развёрнутой ревизии коммита (сервис — из манифеста)",
		ArgsUsage: "<commit-revision>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    manifestFlag,
				Aliases: []string{"f"},
				Value:   defaultManifestPath,
				Usage:   "путь к манифесту (по умолчанию stapel.toml, при его отсутствии paas.toml, затем protocols.toml)",
			},
			&cli.StringFlag{
				Name:  formFlag,
				Value: defaultFormPath,
				Usage: "путь к форме сервиса (DEP-02); файла нет — версия публикуется без формы",
			},
			&cli.StringFlag{
				Name:  imageFlag,
				Usage: "адрес образа этой версии; обязателен вместе с формой",
			},
			&cli.StringFlag{
				Name:    environmentFlag,
				Aliases: []string{"e"},
				Value:   defaultEnvironment,
				Usage:   "окружение публикации — окружение организации",
			},
			&cli.StringFlag{
				Name:  branchFlag,
				Usage: "ветка, из которой собрана версия (в CI — ref сборки); не указана — платформа её не знает",
			},
		},
		Action: c.run,
	}
}

func (c *Command) run(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() != 1 {
		return fmt.Errorf("нужно указать <commit-revision> (имя сервиса берётся из манифеста)")
	}

	version, err := c.publisher.Execute(ctx, usecases.PublishVersionInput{
		CommitRevision: cmd.Args().Get(0),
		Environment:    cmd.String(environmentFlag),
		Branch:         cmd.String(branchFlag),
		ManifestPath:   cmd.String(manifestFlag),
		FormPath:       cmd.String(formFlag),
		Image:          cmd.String(imageFlag),
	})
	if err != nil {
		return err
	}

	// Идентификатор версии — на stdout отдельной строкой: его без разбора
	// подхватывает следующий шаг выкатки (`id=$(stapel versions publish …)`).
	// Человекочитаемое подтверждение уходит на stderr, чтобы не мешать автоматике.
	fmt.Fprintln(cmd.Root().Writer, version.ID)
	fmt.Fprintf(cmd.Root().ErrWriter, "✓ Версия %d (%s) зафиксирована для ревизии %s\n",
		version.Number, version.Environment, version.CommitRevision)
	return nil
}
