package store

import "errors"

// ErrInvalidContent indicates that a note's content is empty or whitespace-only.
var ErrInvalidContent = errors.New("note content must not be empty")

// Note represents a persisted note record matching contracts/openapi.yaml.
// 结构体字段与 JSON tag 必须与跨端契约 Note 模型保持一致。
type Note struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
