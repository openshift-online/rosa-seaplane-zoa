package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/openshift-online/rosa-seaplane-zoa/pkg/kubeconfigmint"
)

const kubeconfigMintAction = "kubeconfig_mint"

type kubeconfigMintRequest struct {
	Namespace string `json:"namespace"`
	Secret    string `json:"secret"`
}

type kubeconfigMintResponse struct {
	Kubeconfig string `json:"kubeconfig"`
}

// handleKubeconfigMint reads the HyperShift admin kubeconfig from the management
// cluster and returns a one-hour kubeconfig. The token is only written to this
// HTTP response. It is not logged and not stored as Trusted Action output.
func (h *Handler) handleKubeconfigMint(w http.ResponseWriter, r *http.Request) {
	caller := authenticatedCallerARN(r)
	if !kubeconfigmint.CallerAllowed(caller, h.cfg.KubeconfigMintCallers) {
		h.logger.Info("kubeconfig mint denied", "caller_arn", caller, "target_cluster", h.cfg.TargetCluster)
		h.recordAudit(r, http.StatusForbidden, kubeconfigMintAction, "")
		writeError(w, http.StatusForbidden, "forbidden", "caller is not allowed to mint a kubeconfig")
		return
	}
	if h.cfg.TargetType != "mc" {
		h.recordAudit(r, http.StatusConflict, kubeconfigMintAction, "")
		writeError(w, http.StatusConflict, "wrong_target", "kubeconfig minting runs on the management cluster")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		h.recordAudit(r, http.StatusBadRequest, kubeconfigMintAction, "")
		writeError(w, http.StatusBadRequest, "invalid_body", "failed to read request body")
		return
	}
	var req kubeconfigMintRequest
	if err := json.Unmarshal(body, &req); err != nil {
		h.recordAudit(r, http.StatusBadRequest, kubeconfigMintAction, "")
		writeError(w, http.StatusBadRequest, "invalid_body", "request body must be JSON")
		return
	}
	req.Namespace = strings.TrimSpace(req.Namespace)
	req.Secret = strings.TrimSpace(req.Secret)
	if !kubeconfigmint.ValidTarget(req.Namespace, req.Secret) {
		h.recordAudit(r, http.StatusBadRequest, kubeconfigMintAction, "")
		writeError(w, http.StatusBadRequest, "invalid_target", "namespace and secret must name a hosted-cluster admin kubeconfig")
		return
	}

	kube := h.executor.KubeClient()
	if kube == nil {
		h.recordAudit(r, http.StatusServiceUnavailable, kubeconfigMintAction, "")
		writeError(w, http.StatusServiceUnavailable, "unavailable", "management cluster client is not configured")
		return
	}
	secret, err := kube.CoreV1().Secrets(req.Namespace).Get(r.Context(), req.Secret, metav1.GetOptions{})
	if err != nil {
		h.logger.Info("kubeconfig mint secret read failed", "caller_arn", caller, "namespace", req.Namespace, "secret", req.Secret, "error", err)
		h.recordAudit(r, http.StatusNotFound, kubeconfigMintAction, "")
		writeError(w, http.StatusNotFound, "not_found", "admin kubeconfig secret was not found")
		return
	}
	admin, err := kubeconfigmint.KubeconfigFromSecret(secret)
	if err != nil {
		h.recordAudit(r, http.StatusConflict, kubeconfigMintAction, "")
		writeError(w, http.StatusConflict, "invalid_secret", "admin kubeconfig secret has no kubeconfig key")
		return
	}

	mint := h.mintKubeconfig
	if mint == nil {
		mint = kubeconfigmint.Mint
	}
	contextName := strings.TrimSuffix(req.Secret, "-admin-kubeconfig")
	kubeconfig, err := mint(r.Context(), admin, contextName)
	if err != nil {
		h.logger.Info("kubeconfig mint failed", "caller_arn", caller, "namespace", req.Namespace, "secret", req.Secret)
		h.recordAudit(r, http.StatusBadGateway, kubeconfigMintAction, "")
		writeError(w, http.StatusBadGateway, "mint_failed", "failed to mint a kubeconfig")
		return
	}

	h.logger.Info("kubeconfig mint allowed", "caller_arn", caller, "namespace", req.Namespace, "secret", req.Secret)
	h.recordAudit(r, http.StatusOK, kubeconfigMintAction, "")
	writeJSON(w, http.StatusOK, kubeconfigMintResponse{Kubeconfig: kubeconfig})
}
