package models

import "errors"

// Ошибки описывают типовые результаты операций с доменными объектами.
var (
	// ErrNotFound означает, что запрошенный объект не найден.
	ErrNotFound = errors.New("ErrNotFound")
	// ErrInternal означает внутренний сбой при работе с объектом.
	ErrInternal = errors.New("InternalError")
	// ErrAlreadyExist означает, что объект с теми же ключевыми данными уже существует.
	ErrAlreadyExist = errors.New("AlreadyExist")
	// ErrLinkExpired означает, что срок действия ссылки истёк.
	ErrLinkExpired = errors.New("LinkExpired")
)
