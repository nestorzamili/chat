package request

type CreateMessageReq struct {
	ConversationID string  `json:"conversation_id" validate:"required,uuid"`
	Content        string  `json:"content" validate:"required,min=1,max=4096"`
	MessageType    string  `json:"message_type" validate:"omitempty,oneof=text image file"`
	ReplyToID      *string `json:"reply_to_id,omitempty" validate:"omitempty,uuid"`
	SenderID       string  `json:"-"`
}

type GetMessagesReq struct {
	ConversationID string `param:"conversation_id" validate:"required,uuid"`
	UserID         string `json:"-"`
	Page           int    `query:"page" validate:"omitempty,min=1"`
	Limit          int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Before         string `query:"before" validate:"omitempty,uuid"`
}

type UpdateMessageReq struct {
	ID       string `param:"id" validate:"required,uuid"`
	Content  string `json:"content" validate:"required,min=1,max=4096"`
	SenderID string `json:"-"`
}

type MarkAsReadReq struct {
	ConversationID string `json:"conversation_id" validate:"required,uuid"`
	MessageID      string `json:"message_id" validate:"required,uuid"`
	UserID         string `json:"-"`
}
