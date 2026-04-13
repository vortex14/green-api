package service

import "errors"

var (
	ErrIDInstanceRequired    = errors.New("idInstance is required")
	ErrAPITokenRequired      = errors.New("apiTokenInstance is required")
	ErrChatIDRequired        = errors.New("chatId is required")
	ErrMessageRequired       = errors.New("message is required")
	ErrURLFileRequired       = errors.New("urlFile is required")
	ErrMarshalResponseFailed = errors.New("marshal response failed")
)
