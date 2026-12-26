// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/bl4ko/k9s/internal/client"
	"github.com/bl4ko/k9s/internal/render/helm"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

const helmReleasePrefix = "sh.helm.release.v1."

var helmGzipMagic = []byte{0x1f, 0x8b, 0x08}

func decodeHelmRelease(encoded string) (*helm.Release, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	if len(raw) > len(helmGzipMagic) && bytes.Equal(raw[:len(helmGzipMagic)], helmGzipMagic) {
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		raw, err = io.ReadAll(gz)
		if err != nil {
			return nil, err
		}
	}
	var rel helm.Release
	if err := json.Unmarshal(raw, &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func useHelmConfigMaps() bool {
	switch strings.ToLower(os.Getenv("HELM_DRIVER")) {
	case "configmap", "configmaps":
		return true
	default:
		return false
	}
}

func listHelmReleases(ctx context.Context, conn client.Connection, ns, nameFilter string) ([]*helm.Release, error) {
	dial, err := conn.Dial()
	if err != nil {
		return nil, err
	}
	if ns == client.NamespaceAll {
		ns = ""
	}
	selector := "owner=helm"
	if nameFilter != "" {
		selector += ",name=" + nameFilter
	}
	opts := metav1.ListOptions{LabelSelector: selector}

	var payloads [][]byte
	if useHelmConfigMaps() {
		cms, err := dial.CoreV1().ConfigMaps(ns).List(ctx, opts)
		if err != nil {
			return nil, err
		}
		payloads = make([][]byte, 0, len(cms.Items))
		for i := range cms.Items {
			if v, ok := cms.Items[i].Data["release"]; ok {
				payloads = append(payloads, []byte(v))
			}
		}
	} else {
		secs, err := dial.CoreV1().Secrets(ns).List(ctx, opts)
		if err != nil {
			return nil, err
		}
		payloads = make([][]byte, 0, len(secs.Items))
		for i := range secs.Items {
			if v, ok := secs.Items[i].Data["release"]; ok {
				payloads = append(payloads, v)
			}
		}
	}

	rels := make([]*helm.Release, 0, len(payloads))
	for _, p := range payloads {
		rel, err := decodeHelmRelease(string(p))
		if err != nil {
			continue
		}
		rels = append(rels, rel)
	}
	slices.SortFunc(rels, func(a, b *helm.Release) int {
		if c := cmp.Compare(a.Namespace, b.Namespace); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.Version, b.Version)
	})
	return rels, nil
}

func getHelmRelease(ctx context.Context, conn client.Connection, ns, name string, version int) (*helm.Release, error) {
	if version > 0 {
		dial, err := conn.Dial()
		if err != nil {
			return nil, err
		}
		objName := fmt.Sprintf("%s%s.v%d", helmReleasePrefix, name, version)
		var encoded string
		if useHelmConfigMaps() {
			cm, err := dial.CoreV1().ConfigMaps(ns).Get(ctx, objName, metav1.GetOptions{})
			if err != nil {
				return nil, err
			}
			encoded = cm.Data["release"]
		} else {
			sec, err := dial.CoreV1().Secrets(ns).Get(ctx, objName, metav1.GetOptions{})
			if err != nil {
				return nil, err
			}
			encoded = string(sec.Data["release"])
		}
		return decodeHelmRelease(encoded)
	}

	rels, err := listHelmReleases(ctx, conn, ns, name)
	if err != nil {
		return nil, err
	}
	if len(rels) == 0 {
		return nil, fmt.Errorf("release %s/%s not found", ns, name)
	}
	return rels[len(rels)-1], nil
}

func coalesceHelmValues(defaults, overrides map[string]any) map[string]any {
	out := make(map[string]any, len(defaults)+len(overrides))
	maps.Copy(out, defaults)
	for k, v := range overrides {
		if v == nil {
			delete(out, k)
			continue
		}
		if subOver, ok := v.(map[string]any); ok {
			if subDef, ok := out[k].(map[string]any); ok {
				out[k] = coalesceHelmValues(subDef, subOver)
				continue
			}
		}
		out[k] = v
	}
	return out
}

func runHelmCLI(ctx context.Context, flags *genericclioptions.ConfigFlags, ns string, args ...string) error {
	bin, err := exec.LookPath("helm")
	if err != nil {
		return fmt.Errorf("helm binary not found in PATH: %w", err)
	}
	cmdArgs := make([]string, 0, len(args)+6)
	if flags != nil {
		if flags.KubeConfig != nil && *flags.KubeConfig != "" {
			cmdArgs = append(cmdArgs, "--kubeconfig", *flags.KubeConfig)
		}
		if flags.Context != nil && *flags.Context != "" {
			cmdArgs = append(cmdArgs, "--kube-context", *flags.Context)
		}
	}
	if ns != "" && ns != client.NamespaceAll {
		cmdArgs = append(cmdArgs, "--namespace", ns)
	}
	cmdArgs = append(cmdArgs, args...)

	cmd := exec.CommandContext(ctx, bin, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s: %w", msg, err)
		}
		return err
	}
	return nil
}
