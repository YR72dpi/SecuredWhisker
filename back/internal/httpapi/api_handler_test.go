package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"securedWhisker/back/internal/cache"
	"securedWhisker/back/internal/config"
	"securedWhisker/back/internal/cryptoutil"
)

func newTestDeps(t *testing.T) *Dependencies {
	t.Helper()
	rsaService, err := cryptoutil.LoadOrGenerate(t.TempDir())
	if err != nil {
		t.Fatalf("LoadOrGenerate failed: %v", err)
	}

	logger := logrus.New()
	logger.SetLevel(logrus.PanicLevel) // keep test output quiet

	return &Dependencies{
		Config:     &config.Config{AppEnv: "test"},
		Logger:     logger,
		RSAService: rsaService,
		Cache:      cache.NewTTLCache(),
	}
}

func TestGetServerPublicKey_ReturnsBase64EncodedPEMAndServerTime(t *testing.T) {
	gin.SetMode(gin.TestMode)
	deps := newTestDeps(t)

	router := gin.New()
	router.GET("/api/publicKey", deps.GetServerPublicKey)

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/publicKey", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}

	var body map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if body["message"] != "ok" {
		t.Fatalf("expected message 'ok', got %v", body["message"])
	}
	if _, ok := body["server_time"]; !ok {
		t.Fatalf("expected a server_time field to be injected, got %v", body)
	}

	encodedKey, ok := body["publicKey"].(string)
	if !ok {
		t.Fatalf("expected publicKey to be a string, got %v", body["publicKey"])
	}
	decoded, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil {
		t.Fatalf("publicKey is not valid base64: %v", err)
	}
	if string(decoded) != string(deps.RSAService.PublicKeyPEM) {
		t.Fatalf("decoded public key does not match the service's public key PEM")
	}
}
