package port

import (
	"context"

	"green-api/internal/app/model"
)

// GreenAPIUseCase ...
type GreenAPIUseCase interface {
	// GetSettings возвращает настройки инстанса
	GetSettings(ctx context.Context, creds model.InstanceCredentials) (model.MethodResponse, error)
	// GetStateInstance возвращает текущее состояние инстанса
	GetStateInstance(ctx context.Context, creds model.InstanceCredentials) (model.MethodResponse, error)
	// SendMessage отправляет текстовое сообщение в указанный чат
	SendMessage(ctx context.Context, req model.SendMessageRequest) (model.MethodResponse, error)
	// SendFileByURL отправляет файл по URL в указанный чат
	SendFileByURL(ctx context.Context, req model.SendFileByURLRequest) (model.MethodResponse, error)
}
