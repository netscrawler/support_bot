package models

import "fmt"

// TgChatDTO представляет чат для отправки уведомлений.
type TgChatDTO struct {
	// ID — идентификатор записи в базе данных.
	ID int `db:"id" json:"id"`
	// ChatID — идентификатор чата Telegram.
	ChatID int64 `db:"chat_id" json:"chat_id"`
	// Title — название чата.
	Title string `db:"title" json:"title"`
	// Type — тип чата Telegram: личный, группа, супергруппа или канал.
	Type string `db:"type" json:"type"`
	// Description — описание чата, если оно задано.
	Description *string `db:"description" json:"description"`
	// IsActive — разрешена ли доставка сообщений в чат.
	IsActive bool `db:"is_active" json:"is_active"`
	// ChType — тип канала доставки.
	ChType string `db:"ch_type"`
	// ThreadID — идентификатор темы чата.
	ThreadID int64
}

// NewTgChatDTO создаёт описание чата Telegram для доставки уведомлений.
func NewTgChatDTO(id int64, title, cType, desc string) *TgChatDTO {
	return &TgChatDTO{
		ChatID:      id,
		Title:       title,
		Type:        cType,
		Description: &desc,
		ChType:      ChatTypeTg,
	}
}

// Activate разрешает доставку уведомлений в чат.
func (c *TgChatDTO) Activate() {
	c.IsActive = true
}

// DeActivate запрещает доставку уведомлений в чат.
func (c *TgChatDTO) DeActivate() {
	c.IsActive = false
}

// String возвращает краткое описание чата с его идентификатором и названием.
func (c *TgChatDTO) String() string {
	return fmt.Sprintf(`Чат: 
	ID: %d
	Title: %s`, c.ChatID, c.Title)
}
