package sessionplane

import (
	"os"
	"strings"
)

// ZoaDeploymentName returns ZOA_DEPLOYMENT_NAME (required for session-plane and break-glass e2e).
func ZoaDeploymentName() string {
	return strings.TrimSpace(os.Getenv("ZOA_DEPLOYMENT_NAME"))
}
