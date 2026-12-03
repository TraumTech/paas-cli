package protocolpublishcommandcli

import (
	"context"

	"github.com/TraumTech/stapel-cli/internal/entities"
	"github.com/TraumTech/stapel-cli/internal/usecases"
)

//go:generate go run go.uber.org/mock/mockgen@latest -destination=dependencies_mock_test.go -package=protocolpublishcommandcli github.com/TraumTech/stapel-cli/internal/controllers/protocol_publish_command_cli ProtocolPublisher

// ProtocolPublisher — use case публикации протоколов манифеста под версией;
// интерфейс держим в контроллере для тестируемости команды.
type ProtocolPublisher interface {
	Execute(ctx context.Context, in usecases.PublishProtocolInput) (*entities.ProtocolPublishReport, error)
}
