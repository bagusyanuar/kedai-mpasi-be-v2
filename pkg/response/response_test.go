package response_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bagusyanuar/kedai-mpasi-be-v2/pkg/response"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

func TestResponseAndValidateOrFail(t *testing.T) {
	type payload struct {
		Name  string `json:"name" validate:"required"`
		Email string `json:"email" validate:"required,email"`
	}

	app := fiber.New()
	app.Post("/test", func(c fiber.Ctx) error {
		var req payload
		if err := c.Bind().Body(&req); err != nil {
			return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "bad body")
		}
		if ok, err := response.ValidateOrFail(c, req); !ok {
			return err
		}
		return response.Success(c, fiber.StatusOK, "ok", req)
	})

	badBody, _ := json.Marshal(map[string]string{"name": "", "email": "not-an-email"})
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)

	goodBody, _ := json.Marshal(map[string]string{"name": "Budi", "email": "budi@example.com"})
	reqOK := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(goodBody))
	reqOK.Header.Set("Content-Type", "application/json")
	respOK, err := app.Test(reqOK)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, respOK.StatusCode)
}
