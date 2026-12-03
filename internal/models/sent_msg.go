package models

import (
	"time"

	"github.com/max-messenger/max-bot-api-client-go/v2/model"
	"github.com/mymmrac/telego"
)

// TgChat задаёт чат и тему Telegram для отправки сообщения.
type TgChat struct {
	// ChatID — идентификатор чата назначения.
	ChatID int64
	// ThreadID — идентификатор темы чата.
	ThreadID int
}

// SentMessage хранит сведения об отправленном сообщении для последующей очистки.
type SentMessage struct {
	// ID — идентификатор записи в базе данных.
	ID int64 `db:"id"`

	// MessageID — числовой идентификатор сообщения Telegram.
	MessageID int `db:"message_id"`
	// MessageIDStr — строковый идентификатор сообщения Max.
	MessageIDStr *string `db:"message_id_str"`

	// Time — время отправки сообщения.
	Time time.Time `db:"sent_at"`

	// ChatID — идентификатор чата назначения.
	ChatID int64 `db:"chat_id"`

	// ThreadID — идентификатор темы чата.
	ThreadID int `db:"thread_id"`

	// Title — название чата назначения.
	Title string `db:"title"`

	// Deleted — признак удаления сообщения.
	Deleted bool `db:"deleted"`
	// ChType — тип канала доставки.
	ChType string `db:"ch_type"`
}

// NewFromTelego преобразует сообщение Telegram в запись об отправке; nil остаётся nil.
func NewFromTelego(msg *telego.Message) *SentMessage {
	if msg == nil {
		return nil
	}

	return &SentMessage{
		MessageID: msg.MessageID,
		Time:      time.Unix(msg.GetDate(), 0),
		ChatID:    msg.Chat.ID,
		ThreadID:  msg.MessageThreadID,
		Title:     msg.Chat.Title,
		ChType:    ChatTypeTg,
	}
}

// NewFromTelegoMany преобразует список сообщений Telegram в записи об отправке.
func NewFromTelegoMany(msgs []telego.Message) []SentMessage {
	retMsg := make([]SentMessage, 0, len(msgs))
	for _, msg := range msgs {
		retMsg = append(retMsg, *NewFromTelego(&msg))
	}

	return retMsg
}

// NewMsgFromMax преобразует сообщение Max в запись об отправке.
func NewMsgFromMax(msg model.Message) *SentMessage {
	return &SentMessage{
		MessageIDStr: &msg.Body.Mid,
		Time:         time.UnixMilli(msg.Timestamp),
		ChatID:       msg.Recipient.ChatID,
		ThreadID:     0,
		Title:        "max chat",
		ChType:       ChatTypeMax,
	}
}
