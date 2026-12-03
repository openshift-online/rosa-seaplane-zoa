package cli

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
)

// Target steady state: SigV4 to the ZOA API Lambda (ZOA_API_URL / newRealClient) only from inside
// the boundary, using the ECS task role (loadBoundaryAPIAWSConfig). Direct API from a laptop or
// CI worker should go away once TA e2e and operators always use a boundary session.
//
// Transitional split (same ZOA_API_URL, different credential mode — detected via ECS env, not the URL):
//   - Boundary task (Fargate): task role only; break-glass shell env must not affect Lambda invoke.
//   - Outside boundary: loadCallerAPIAWSConfig — TEMPORARY. Exists only while TA e2e in Prow calls
//     the API directly with regional profiles (rrp-rc / rrp-mc). Remove or reject this path when
//     those tests run via session start|join --exec-script inside the task.
func runningInBoundaryTask() bool {
	if os.Getenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI") != "" {
		return true
	}
	if os.Getenv("ECS_CONTAINER_METADATA_URI_V4") != "" {
		return true
	}
	if os.Getenv("ECS_CONTAINER_METADATA_URI") != "" {
		return true
	}
	return false
}

// loadAPIAWSConfigForRealClient picks boundary (target) vs caller (temporary e2e/laptop) loaders.
func loadAPIAWSConfigForRealClient(ctx context.Context, region string) (aws.Config, error) {
	if runningInBoundaryTask() {
		return loadBoundaryAPIAWSConfig(ctx, region)
	}
	return loadCallerAPIAWSConfig(ctx, region)
}

// loadCallerAPIAWSConfig is TEMPORARY: default AWS chain (AWS_PROFILE, AWS_CONFIG_FILE, env keys).
// Only required for TA e2e direct-API against the Lambda from CI until that suite moves into
// boundary exec-script. When direct API is no longer supported, delete this and require
// runningInBoundaryTask() for newRealClient (or route TA only through boundary ZOA_API_URL).
func loadCallerAPIAWSConfig(ctx context.Context, region string) (aws.Config, error) {
	if region == "" {
		region = os.Getenv("AWS_REGION")
		if region == "" {
			region = os.Getenv("AWS_DEFAULT_REGION")
		}
	}
	opts := []func(*awsconfig.LoadOptions) error{}
	if region != "" {
		opts = append(opts, awsconfig.WithRegion(region))
	}
	return awsconfig.LoadDefaultConfig(ctx, opts...)
}

// loadBoundaryAPIAWSConfig is the intended long-term path for API SigV4 (boundary task role only).
// Strips break-glass profiles/keys from the process env and ignores shared config files so only
// ECS container credentials (task IAM role) sign requests to ZOA_API_URL.
func loadBoundaryAPIAWSConfig(ctx context.Context, region string) (aws.Config, error) {
	clearBreakglassAWSFromProcessEnv()
	if region == "" {
		region = os.Getenv("AWS_REGION")
		if region == "" {
			region = os.Getenv("AWS_DEFAULT_REGION")
		}
	}
	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithSharedConfigFiles([]string{}),
		awsconfig.WithSharedCredentialsFiles([]string{}),
	}
	if region != "" {
		opts = append(opts, awsconfig.WithRegion(region))
	}
	return awsconfig.LoadDefaultConfig(ctx, opts...)
}

func clearBreakglassAWSFromProcessEnv() {
	for _, key := range []string{
		"AWS_PROFILE",
		"AWS_DEFAULT_PROFILE",
		"AWS_SHARED_CREDENTIALS_FILE",
		"AWS_ACCESS_KEY_ID",
		"AWS_SECRET_ACCESS_KEY",
		"AWS_SESSION_TOKEN",
	} {
		_ = os.Unsetenv(key)
	}
}
