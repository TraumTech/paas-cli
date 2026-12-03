package entities_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/TraumTech/stapel-cli/internal/entities"
)

func TestCandidateContractValidate(t *testing.T) {
	tests := []struct {
		name     string
		document string
		wantErr  error
	}{
		{name: "валидный OpenAPI", document: `{"openapi":"3.1.0","paths":{"/x":{}}}`, wantErr: nil},
		{name: "пустой документ", document: "", wantErr: entities.ErrEmptyProtocol},
		{name: "не JSON", document: "<html>", wantErr: entities.ErrInvalidProtocol},
		{name: "нет paths", document: `{"openapi":"3.1.0"}`, wantErr: entities.ErrInvalidProtocol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &entities.CandidateContract{Document: []byte(tt.document)}
			assert.ErrorIs(t, c.Validate(), tt.wantErr)
		})
	}
}

// Для gRPC-контракта достаточно непустого текста: синтаксис .proto проверяет
// платформа, JSON-проверка OpenAPI к нему не применяется.
func TestCandidateContractValidate_GRPC(t *testing.T) {
	tests := []struct {
		name     string
		document string
		wantErr  error
	}{
		{name: "непустой .proto", document: "syntax = \"proto3\";", wantErr: nil},
		{name: "пустой документ", document: " \n\t", wantErr: entities.ErrEmptyProtocol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &entities.CandidateContract{Format: entities.ProtocolFormatGRPC, Document: []byte(tt.document)}
			assert.ErrorIs(t, c.Validate(), tt.wantErr)
		})
	}
}
