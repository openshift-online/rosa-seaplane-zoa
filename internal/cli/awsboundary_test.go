package cli

import (
	"context"
	"os"
	"testing"
)

func TestLoadBoundaryAPIAWSConfig_WhenBreakglassEnvSet_ItShouldIgnoreSharedCredentialsFile(t *testing.T) {
	t.Setenv("AWS_PROFILE", "zoa-bg-should-not-use")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/fake-credentials")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	t.Setenv("AWS_SESSION_TOKEN", "token")

	if _, err := loadBoundaryAPIAWSConfig(context.Background(), "us-east-1"); err != nil {
		t.Fatalf("load config: %v", err)
	}
	if os.Getenv("AWS_ACCESS_KEY_ID") != "" || os.Getenv("AWS_PROFILE") != "" {
		t.Fatal("expected break-glass env cleared for zoa API client")
	}
}

func TestLoadBoundaryAPIAWSConfig_WhenRegionUnset_ItShouldReadAWSRegionEnv(t *testing.T) {
	t.Setenv("AWS_REGION", "eu-west-1")
	cfg, err := loadBoundaryAPIAWSConfig(context.Background(), "")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Region != "eu-west-1" {
		t.Fatalf("region = %q, want eu-west-1", cfg.Region)
	}
}

func TestRunningInBoundaryTask_WhenECSCredentialsURISet_ItShouldReturnTrue(t *testing.T) {
	t.Setenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "/v2/credentials/abc")
	t.Setenv("ECS_CONTAINER_METADATA_URI", "")
	t.Setenv("ECS_CONTAINER_METADATA_URI_V4", "")
	if !runningInBoundaryTask() {
		t.Fatal("expected boundary task when container credentials URI is set")
	}
}

func TestRunningInBoundaryTask_WhenNoECSSignals_ItShouldReturnFalse(t *testing.T) {
	t.Setenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "")
	t.Setenv("ECS_CONTAINER_METADATA_URI", "")
	t.Setenv("ECS_CONTAINER_METADATA_URI_V4", "")
	if runningInBoundaryTask() {
		t.Fatal("expected caller path when no ECS boundary signals")
	}
}

func TestLoadAPIAWSConfigForRealClient_WhenNotInBoundary_ItShouldNotClearBreakglassEnv(t *testing.T) {
	t.Setenv("AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", t.TempDir()+"/fake-credentials")
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAKEEP")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")

	if _, err := loadAPIAWSConfigForRealClient(context.Background(), "us-east-1"); err != nil {
		t.Fatalf("load config: %v", err)
	}
	if os.Getenv("AWS_ACCESS_KEY_ID") != "AKIAKEEP" {
		t.Fatalf("AWS_ACCESS_KEY_ID = %q, want AKIAKEEP", os.Getenv("AWS_ACCESS_KEY_ID"))
	}
	if os.Getenv("AWS_SHARED_CREDENTIALS_FILE") == "" {
		t.Fatal("expected break-glass shared credentials path to remain for caller path")
	}
}
