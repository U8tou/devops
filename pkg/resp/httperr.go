package resp

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func ErrUnauthorized() error {
	return echo.NewHTTPError(http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
}

func ErrForbidden() error {
	return echo.NewHTTPError(http.StatusForbidden, http.StatusText(http.StatusForbidden))
}

func ErrNotFound() error {
	return echo.NewHTTPError(http.StatusNotFound, http.StatusText(http.StatusNotFound))
}

func ErrUpgradeRequired() error {
	return echo.NewHTTPError(http.StatusUpgradeRequired, http.StatusText(http.StatusUpgradeRequired))
}

func ErrBadRequest(msg string) error {
	if msg == "" {
		msg = http.StatusText(http.StatusBadRequest)
	}
	return echo.NewHTTPError(http.StatusBadRequest, msg)
}
