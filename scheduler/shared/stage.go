package shared

import (
	"os"

	"github.com/rs/zerolog"
)

type Stage string

const (
	STAGE_DEV     Stage = "dev"
	STAGE_STAGING Stage = "staging"
	STAGE_PROD    Stage = "prod"
)

// GetStage returns the current deployment stage
func GetStage() Stage {
	stage := os.Getenv("STAGE")
	switch stage {
	case "staging":
		return STAGE_STAGING
	case "prod", "production":
		return STAGE_PROD
	default:
		return STAGE_DEV
	}
}

// GetLogLevel returns the appropriate log level based on the stage
func GetLogLevel() zerolog.Level {
	switch GetStage() {
	case STAGE_DEV:
		return zerolog.DebugLevel
	case STAGE_STAGING:
		return zerolog.InfoLevel
	default:
		return zerolog.WarnLevel
	}
}
