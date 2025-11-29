package response

type GlobalResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *MetaRes    `json:"meta,omitempty"`
}

type MetaRes struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func NewSuccessResponse(message string, data interface{}) GlobalResponse {
	return GlobalResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	}
}

func NewSuccessResponseWithMeta(message string, data interface{}, meta MetaRes) GlobalResponse {
	return GlobalResponse{
		Status:  "success",
		Message: message,
		Data:    data,
		Meta:    &meta,
	}
}

func NewErrorResponse(message string, code int) ErrorResponse {
	return ErrorResponse{
		Status:  "error",
		Message: message,
		Code:    code,
	}
}
