package response

import "github.com/gin-gonic/gin"

type successBody struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

type errorBody struct {
	Success bool        `json:"success"`
	Error   interface{} `json:"error"`
}

func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, successBody{Success: true, Data: data})
}

func Error(c *gin.Context, status int, err interface{}) {
	c.JSON(status, errorBody{Success: false, Error: err})
}
