package model

import "encoding/json"

// InstanceCredentials данные авторизации инстанса
type InstanceCredentials struct {
	IDInstance       string `json:"idInstance"`
	APITokenInstance string `json:"apiTokenInstance"`
}

// SendMessageRequest — входные данные для метода sendMessage
type SendMessageRequest struct {
	InstanceCredentials
	ChatID  string `json:"chatId"`
	Message string `json:"message"`
}

// SendFileByURLRequest — входные данные для метода sendFileByUrl
type SendFileByURLRequest struct {
	InstanceCredentials
	ChatID   string `json:"chatId"`
	URLFile  string `json:"urlFile"`
	FileName string `json:"fileName,omitempty"`
	Caption  string `json:"caption,omitempty"`
}

// MethodResponse ответ метода в  JSON
type MethodResponse struct {
	Data json.RawMessage `json:"data"`
}
