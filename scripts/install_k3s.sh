#!/usr/bin/env bash
# install_k3s.sh — Idempotent script to install k3s locally for SignalRoom development.
# This script installs k3s without Traefik (to avoid port 80/443 conflicts) 
# and sets up the kubeconfig for the current user.

set -euo pipefail

CYAN='\033[0;36m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
RESET='\033[0m'

echo -e "${CYAN}▶ Checking k3s installation...${RESET}"

if command -v k3s &> /dev/null; then
    echo -e "${GREEN}✓ k3s is already installed.${RESET}"
    k3s --version
else
    echo -e "${CYAN}▶ Installing k3s...${RESET}"
    # Install k3s:
    # --write-kubeconfig-mode 644 allows the current user to read the config
    # --disable traefik prevents conflicts with local web servers
    curl -sfL https://get.k3s.io | sh -s - --write-kubeconfig-mode 644 --disable traefik
    echo -e "${GREEN}✓ k3s installed successfully.${RESET}"
fi

# Ensure kubeconfig is available for the current user
KUBECONFIG_DEST="$HOME/.kube/config"
K3S_CONFIG="/etc/rancher/k3s/k3s.yaml"

if [ ! -f "$KUBECONFIG_DEST" ] || [ ! -d "$HOME/.kube" ]; then
    echo -e "${CYAN}▶ Setting up kubeconfig in $KUBECONFIG_DEST...${RESET}"
    mkdir -p "$HOME/.kube"
    sudo cp "$K3S_CONFIG" "$KUBECONFIG_DEST"
    sudo chown $(id -u):$(id -g) "$KUBECONFIG_DEST"
    
    # Update server address from 127.0.0.1 to localhost for consistency if needed, 
    # but k3s default is usually fine.
    echo -e "${GREEN}✓ Kubeconfig configured.${RESET}"
else
    # Check if the current config is actually the k3s one
    if ! grep -q "k3s" "$KUBECONFIG_DEST"; then
        echo -e "${YELLOW}⚠ An existing kubeconfig was found at $KUBECONFIG_DEST but it doesn't look like k3s.${RESET}"
        echo -e "  To use k3s, you might need to: export KUBECONFIG=$K3S_CONFIG"
    else
        echo -e "${GREEN}✓ Kubeconfig is already set up.${RESET}"
    fi
fi

echo ""
echo -e "${GREEN}🚀 Local Kubernetes (k3s) is ready!${RESET}"
echo -e "Try running: ${CYAN}kubectl get nodes${RESET}"
echo ""
