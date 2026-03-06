package model

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PaginatedResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total"`
	Page    int         `json:"page"`
	Pages   int         `json:"pages"`
}

func Success(data interface{}) Response {
	return Response{Code: 200, Message: "success", Data: data}
}

func SuccessMessage(msg string) Response {
	return Response{Code: 200, Message: msg}
}

func Error(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}

func Paginated(data interface{}, total int64, page, pageSize int) PaginatedResponse {
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return PaginatedResponse{
		Code:    200,
		Message: "success",
		Data:    data,
		Total:   total,
		Page:    page,
		Pages:   pages,
	}
}
