package main

import (
	"net/http"
    "github.com/labstack/echo/v4/middleware"
	"github.com/labstack/echo/v4"
)

// 構造体の名前は単数形（Event）にするのが一般的です
type Event struct {
    Title     string `json:"title"`
    ID        string `json:"id"`
    StartTime string `json:"startTime"`
    EndTime   string `json:"endTime"`
}

func main() {
	e := echo.New()

 // []Event{ ... } で複数の予定をまとめるリストを作ります
    events := []Event{
        {
            Title:     "Event 1",
            ID:        "1",
            StartTime: "2026-06-01T10:00:00Z",
            EndTime:   "2026-06-01T12:00:00Z",
        },
        // 余力があれば、ここに2件目の予定を足してみてください！
		{
			Title:     "Event 2",
			ID:        "2",
			StartTime: "2026-06-02T14:00:00Z",
			EndTime:   "2026-06-02T16:00:00Z",
		},
    }

	// CORS middleware
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000"},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))
    
	e.GET("/api/events", func(c echo.Context) error {
        // 先ほど作成した events スライスをそのままレスポンスとして返します
        return c.JSON(http.StatusOK, events)
    })
	e.Logger.Fatal(e.Start(":8080"))
	

}
