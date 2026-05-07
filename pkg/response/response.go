package response

import "github.com/gin-gonic/gin"

// ControllerResponse mirrors the Spring ControllerResponse<T>
type ControllerResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Status  int    `json:"status"`
}

func Success[T any](message string, data T) ControllerResponse[T] {
	return ControllerResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
		Status:  200,
	}
}

func Error[T any](message string, data T, status int) ControllerResponse[T] {
	return ControllerResponse[T]{
		Success: false,
		Message: message,
		Data:    data,
		Status:  status,
	}
}

// JSON helpers for Gin handlers
func OK[T any](c *gin.Context, message string, data T) {
	c.JSON(200, Success(message, data))
}

func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, ControllerResponse[any]{
		Success: false,
		Message: message,
		Data:    nil,
		Status:  status,
	})
}

// PageResponse mirrors Spring's PageResponse<T>
type PageResponse[T any] struct {
	Content          []T   `json:"content"`
	TotalElements    int64 `json:"totalElements"`
	TotalPages       int   `json:"totalPages"`
	CurrentPage      int   `json:"currentPage"`
	PageSize         int   `json:"pageSize"`
	HasNext          bool  `json:"hasNext"`
	HasPrevious      bool  `json:"hasPrevious"`
}

func NewPageResponse[T any](content []T, total int64, page, size int) PageResponse[T] {
	totalPages := int(total) / size
	if int(total)%size != 0 {
		totalPages++
	}
	return PageResponse[T]{
		Content:       content,
		TotalElements: total,
		TotalPages:    totalPages,
		CurrentPage:   page,
		PageSize:      size,
		HasNext:       page < totalPages-1,
		HasPrevious:   page > 0,
	}
}
