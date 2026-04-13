package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"green-api/internal/app/model"
	"green-api/internal/app/port"
)

type greenAPIService struct{}

// NewGreenAPIService creates use case implementation.
func NewGreenAPIService() port.GreenAPIUseCase {
	return &greenAPIService{}
}

func (s *greenAPIService) GetSettings(_ context.Context, creds model.InstanceCredentials) (model.MethodResponse, error) {
	if err := validateCredentials(creds); err != nil {
		return model.MethodResponse{}, err
	}

	resp := map[string]any{
		"idInstance": creds.IDInstance,
		"apiUrl":     "https://api.green-api.com",
	}

	return marshalResponse(resp)
}

func (s *greenAPIService) GetStateInstance(_ context.Context, creds model.InstanceCredentials) (model.MethodResponse, error) {
	if err := validateCredentials(creds); err != nil {
		return model.MethodResponse{}, err
	}

	resp := map[string]string{"stateInstance": "authorized", "stateInstanceId": creds.IDInstance}

	return marshalResponse(resp)
}

func (s *greenAPIService) SendMessage(_ context.Context, req model.SendMessageRequest) (model.MethodResponse, error) {
	if err := validateCredentials(req.InstanceCredentials); err != nil {
		return model.MethodResponse{}, err
	}

	if req.ChatID == "" {
		return model.MethodResponse{}, ErrChatIDRequired
	}

	if req.Message == "" {
		return model.MethodResponse{}, ErrMessageRequired
	}

	resp := map[string]any{
		"idMessage": fmt.Sprintf("MSG-%d", time.Now().UnixNano()),
		"chatId":    req.ChatID,
		"message":   req.Message,
		"status":    "accepted",
	}

	return marshalResponse(resp)
}

func (s *greenAPIService) SendFileByURL(_ context.Context, req model.SendFileByURLRequest) (model.MethodResponse, error) {
	if err := validateCredentials(req.InstanceCredentials); err != nil {
		return model.MethodResponse{}, err
	}

	if req.ChatID == "" {
		return model.MethodResponse{}, ErrChatIDRequired
	}

	if req.URLFile == "" {
		return model.MethodResponse{}, ErrURLFileRequired
	}

	resp := map[string]any{
		"idMessage": fmt.Sprintf("FILE-%d", time.Now().UnixNano()),
		"chatId":    req.ChatID,
		"urlFile":   req.URLFile,
		"fileName":  req.FileName,
		"status":    "accepted",
	}

	return marshalResponse(resp)
}

func validateCredentials(creds model.InstanceCredentials) error {
	if creds.IDInstance == "" {
		return ErrIDInstanceRequired
	}

	if creds.APITokenInstance == "" {
		return ErrAPITokenRequired
	}

	return nil
}

func marshalResponse(v any) (model.MethodResponse, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return model.MethodResponse{}, fmt.Errorf("%w: %v", ErrMarshalResponseFailed, err)
	}

	return model.MethodResponse{Data: data}, nil
}
