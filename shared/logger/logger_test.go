package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetupLogger(t *testing.T) {
	cfg := Config{
		Level:  "debug",
		Format: "text",
	}

	logger := Setup(cfg)
	assert.NotNil(t, logger)

	cfgJSON := Config{
		Level:  "error",
		Format: "json",
	}

	loggerJSON := Setup(cfgJSON)
	assert.NotNil(t, loggerJSON)
}
