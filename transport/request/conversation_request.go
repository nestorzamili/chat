package request

type CreateConversationReq struct {
	RecipientPublicID string `json:"recipient_public_id" validate:"required"`
	CreatedBy         string `json:"-"`
}

type GetConversationsReq struct {
	UserID string `json:"-"`
	Page   int    `query:"page" validate:"omitempty,min=1"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
}
