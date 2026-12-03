package initcommandcli

import (
	"context"

	"github.com/TraumTech/paas-cli/internal/usecases"
)

// ServiceInitializer — use case подключения репозитория; интерфейс держим в
// контроллере для тестируемости команды.
type ServiceInitializer interface {
	Execute(ctx context.Context, in usecases.InitServiceInput, confirm usecases.InitServiceConfirmFunc) (*usecases.InitServiceResult, error)
}
