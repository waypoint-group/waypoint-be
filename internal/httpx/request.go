package httpx

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// BindJSON accepts one JSON object with no unknown fields or trailing content.
func BindJSON(c *gin.Context, dst any) error {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != binding.MIMEJSON {
		return ErrInvalidRequestBody
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ErrInvalidRequestBody
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[0] != '{' {
		return ErrInvalidRequestBody
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return ErrInvalidRequestBody
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return ErrInvalidRequestBody
	}
	if binding.Validator != nil {
		if err := binding.Validator.ValidateStruct(dst); err != nil {
			return ErrInvalidRequestBody
		}
	}
	return nil
}
