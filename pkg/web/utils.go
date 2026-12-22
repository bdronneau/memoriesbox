package web

import "github.com/labstack/echo/v5"

// HTTPSuccess struct for simple response
type HTTPSuccess struct {
	Message string `json:"message" example:"I'm a description"`
	Code    int    `json:"code" example:"200"`
}

// NewSimpleResponse generator
func NewSimpleResponse(c *echo.Context, status int, message string) error {
	return c.JSON(status, HTTPSuccess{Code: status, Message: message})
}
