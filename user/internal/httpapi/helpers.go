package httpapi

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// parseUintParam extracts and parses an unsigned integer URL parameter.
func parseUintParam(c *gin.Context, name string) (uint, bool) {
	raw := c.Param(name)
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return uint(value), true
}

// formatUint renders an unsigned integer as a decimal string.
func formatUint(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}
