package constx

import (
	"strconv"

	"pkg/resp"

	"github.com/labstack/echo/v5"
)

func SetLoginId(c *echo.Context, loginId string) {
	c.Set("userID", loginId)
}

func GetLoginId(c *echo.Context) (int64, error) {
	userIDAny := c.Get("userID")
	userID, ok := userIDAny.(string)
	if !ok {
		return 0, resp.ErrUnauthorized()
	}
	return strconv.ParseInt(userID, 10, 64)
}
