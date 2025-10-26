package services

import (
	"context"
	"github.com/go-project/ChatService/internal/models/message"
	"github.com/go-project/ChatService/internal/repositories"
)

type MessageService struct {
	repo *repositories.MessageRepository
}

func NewMessageService(repo *repositories.MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

func (s *MessageService) SendMessage(ctx context.Context, senderID, convID int64, text string) (*message.Message, error) {
	msg := &message.Message{
		ConversationID: convID,
		SenderID:       senderID,
		Text:           text,
	}
	if err := s.repo.Save(ctx, msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func (s *MessageService) GetMessages(ctx context.Context, convID int64, limit int) ([]message.Message, error) {
	return s.repo.GetByConversation(ctx, convID, limit)
}
