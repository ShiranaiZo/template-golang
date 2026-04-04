package helper

type ApiResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewSuccessResponse(message string, data interface{}) ApiResponse {
	return ApiResponse{
		Status:  "success",
		Message: message,
		Data:    data,
	}
}

func NewErrorResponse(message string, data interface{}) ApiResponse {
	return ApiResponse{
		Status:  "error",
		Message: message,
		Data:    data,
	}
}
