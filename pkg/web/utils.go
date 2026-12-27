package web

import "github.com/labstack/echo/v5"

type HTTPSuccess struct {
	Message string `json:"message" example:"I'm a description"`
	Code    int    `json:"code" example:"200"`
}

func NewSimpleResponse(c *echo.Context, status int, message string) error {
	return c.JSON(status, HTTPSuccess{Code: status, Message: message})
}
