// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package argocd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

type DiffOpts struct {
	AppName         string
	AppNamespace    string
	ArgoCDNamespace string
	KubeContext     string
	KubeConfig      string
	ArgoCDContext   string
	HardRefresh     bool
	Resource        *ResourceRef
}

func (o DiffOpts) effectiveArgoNamespace() string {
	if o.ArgoCDNamespace != "" {
		return o.ArgoCDNamespace
	}
	if o.AppNamespace != "" {
		return o.AppNamespace
	}
	return "argocd"
}

func BuildDiffArgs(opts DiffOpts) []string {
	args := []string{"app", "diff", opts.AppName, "--diff-exit-code", "1"}
	if opts.HardRefresh {
		args = append(args, "--hard-refresh")
	}
	if opts.ArgoCDContext != "" {
		if opts.AppNamespace != "" {
			args = append(args, "--app-namespace", opts.AppNamespace)
		}
		args = append(args, "--argocd-context", opts.ArgoCDContext)
	} else {
		argoNS := opts.effectiveArgoNamespace()
		if opts.AppNamespace != "" && opts.AppNamespace != argoNS {
			args = append(args, "--app-namespace", opts.AppNamespace)
		}
		args = append(args, "--core")
		if opts.KubeContext != "" {
			args = append(args, "--kube-context", opts.KubeContext)
		}
	}
	return args
}

func RunDiff(ctx context.Context, opts DiffOpts) (string, error) {
	bin, err := exec.LookPath("argocd")
	if err != nil {
		return "", fmt.Errorf("argocd CLI not found in PATH: %w", err)
	}

	env := append(os.Environ(), "KUBECTL_EXTERNAL_DIFF=diff -u -N")
	if opts.ArgoCDContext == "" {
		tmpKubeConfig, cleanup, err := writeCoreKubeConfig(opts.KubeConfig, opts.KubeContext, opts.effectiveArgoNamespace())
		if err != nil {
			return "", fmt.Errorf("prepare kubeconfig for argocd --core: %w", err)
		}
		defer cleanup()
		env = append(env, "KUBECONFIG="+tmpKubeConfig)
	} else if opts.KubeConfig != "" {
		env = append(env, "KUBECONFIG="+opts.KubeConfig)
	}

	cmd := exec.CommandContext(ctx, bin, BuildDiffArgs(opts)...)
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		// argocd app diff exits 1 when differences are present.
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = err.Error()
			}
			return "", fmt.Errorf("argocd diff failed: %s", msg)
		}
	}

	out := stdout.String()
	if opts.Resource != nil {
		out = FilterDiffForResource(out, *opts.Resource)
	}
	return out, nil
}

// writeCoreKubeConfig writes a minified kubeconfig with the target context's
// namespace set to argoNS so `argocd --core` finds argocd-cm without modifying
// the user's kubeconfig.
func writeCoreKubeConfig(kubeConfigPath, kubeContext, argoNS string) (string, func(), error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeConfigPath != "" {
		rules.ExplicitPath = kubeConfigPath
	}
	rawCfg, err := rules.Load()
	if err != nil {
		return "", nil, err
	}
	ctxName := kubeContext
	if ctxName == "" {
		ctxName = rawCfg.CurrentContext
	}
	origCtx, ok := rawCfg.Contexts[ctxName]
	if !ok {
		return "", nil, fmt.Errorf("kubeconfig context %q not found", ctxName)
	}
	minified := api.NewConfig()
	minified.CurrentContext = ctxName
	ctxCopy := origCtx.DeepCopy()
	ctxCopy.Namespace = argoNS
	minified.Contexts[ctxName] = ctxCopy
	if cl, ok := rawCfg.Clusters[origCtx.Cluster]; ok {
		minified.Clusters[origCtx.Cluster] = cl.DeepCopy()
	}
	if au, ok := rawCfg.AuthInfos[origCtx.AuthInfo]; ok {
		minified.AuthInfos[origCtx.AuthInfo] = au.DeepCopy()
	}

	f, err := os.CreateTemp("", "k9s-argocd-kubeconfig-*")
	if err != nil {
		return "", nil, err
	}
	path := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	if err := clientcmd.WriteToFile(*minified, path); err != nil {
		_ = os.Remove(path)
		return "", nil, err
	}
	return path, func() { _ = os.Remove(path) }, nil
}

// FilterDiffForResource extracts the section for a single resource from `argocd app diff`
// output, where each resource begins with a header line `===== group/Kind namespace/name ======`.
func FilterDiffForResource(diffText string, res ResourceRef) string {
	if strings.TrimSpace(diffText) == "" {
		return ""
	}
	wantGK := res.Kind
	if res.Group != "" {
		wantGK = res.Group + "/" + res.Kind
	}
	wantObj := res.Name
	if res.Namespace != "" {
		wantObj = res.Namespace + "/" + res.Name
	}

	lines := strings.Split(diffText, "\n")
	var out []string
	capturing := false
	for _, line := range lines {
		if strings.HasPrefix(line, "===== ") && strings.HasSuffix(line, "======") {
			fields := strings.Fields(strings.Trim(line, "= "))
			capturing = matchDiffHeader(fields, wantGK, res.Kind, wantObj, res.Name)
		}
		if capturing {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func matchDiffHeader(fields []string, wantGK, wantKind, wantObj, wantName string) bool {
	if len(fields) < 2 {
		return false
	}
	gk, obj := fields[0], fields[1]
	gkMatch := gk == wantGK || gk == "/"+wantKind || gk == wantKind
	objMatch := obj == wantObj || obj == "/"+wantName || obj == wantName
	return gkMatch && objMatch
}
