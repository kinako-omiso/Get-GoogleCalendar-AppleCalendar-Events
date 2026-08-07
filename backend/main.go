package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// 構造体の名前は単数形（Event）にするのが一般的です
type Event struct {
	Title string `json:"title"`
	ID    string `json:"id"`
	Start string `json:"start"`
	End   string `json:"end"`
}

func main() {
	e := echo.New()

	events := []Event{
		{
			Title: "Event 1",
			ID:    "1",
			Start: "2026-07-01T10:00:00Z",
			End:   "2026-07-01T12:00:00Z",
		},
		{
			Title: "Event 2",
			ID:    "2",
			Start: "2026-07-02T14:00:00Z",
			End:   "2026-07-02T16:00:00Z",
		},
	}

	// CORS middleware
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	e.GET("/api/events", func(c echo.Context) error {
		return c.JSON(http.StatusOK, events)
	})
	e.Logger.Fatal(e.Start(":8080"))

}
