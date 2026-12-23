package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseShorebirdOutput(t *testing.T) {
	tests := []struct {
		name            string
		stdout          string
		wantReleaseVer  string
		wantPatchNumber string
	}{
		{
			name:           "release version with ansi colors and emoji",
			stdout:         "Some build logs...\n\x1b[36m📦 Release Version: 1.2.3\x1b[0m\nDone",
			wantReleaseVer: "1.2.3",
		},
		{
			name:            "published patch line",
			stdout:          "Building...\n✅ Published Patch 4!\nDone",
			wantPatchNumber: "4",
		},
		{
			name:   "no match returns empty, never errors",
			stdout: "nothing useful here",
		},
		{
			// Real stdout/stderr captured from a live `shorebird patch ios` run that actually
			// uploaded and promoted a patch (not --dry-run): the CLI prints "📦 Release Version: X"
			// during its pre-flight summary, then "✅ Published Patch N!" on success.
			name: "real patch success output",
			stdout: "🚀 Ready to publish a new patch!\n\n📱 App: kqed_flutter_mobile\n📦 Release Version: 9.24.0+512\n" +
				"🕹️  Platform: iOS [arm64 (2.93 MB)]\n🟢 Track: Stable\n\nStarting Creating patch...\nDone Creating patch\n" +
				"Starting Promoting patch to stable...\nDone Promoting patch to stable\n\n✅ Published Patch 5!\n",
			wantReleaseVer:  "9.24.0+512",
			wantPatchNumber: "5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rv, pn := parseShorebirdOutput(tt.stdout)
			assert.Equal(t, tt.wantReleaseVer, rv)
			assert.Equal(t, tt.wantPatchNumber, pn)
		})
	}
}

func TestBuildPatchArgs(t *testing.T) {
	cfg := config{
		ReleaseVersion:   "latest",
		Track:            "stable",
		AllowNativeDiffs: true,
		IOSCodesign:      false,
	}
	spec := platformSpec{displayName: "iOS", platformArg: "ios"}

	args, err := buildPatchArgs(cfg, spec)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"--json", "patch", "ios",
		"--release-version=latest",
		"--track=stable",
		"--allow-native-diffs",
		"--no-codesign",
	}, args)
}

func TestBuildPatchArgs_IOSExportFlags(t *testing.T) {
	cfg := config{
		IOSCodesign:           true,
		IOSExportMethod:       "app-store",
		IOSExportOptionsPlist: "ios/ExportOptions.plist",
		IOSMinLinkPercentage:  "90",
	}
	spec := platformSpec{displayName: "iOS", platformArg: "ios"}

	args, err := buildPatchArgs(cfg, spec)
	require.NoError(t, err)

	assert.Contains(t, args, "--export-method=app-store")
	assert.Contains(t, args, "--export-options-plist=ios/ExportOptions.plist")
	assert.Contains(t, args, "--min-link-percentage=90")
}

func TestBuildPatchArgs_DartDefinesAndAdditionalParams(t *testing.T) {
	cfg := config{
		DartDefines:      []string{"API_URL=https://example.com"},
		DartDefineFiles:  []string{"config.json"},
		AdditionalParams: "--public-key-cmd=echo",
	}
	spec := platformSpec{displayName: "Android", platformArg: "android", additionalParams: "--no-tree-shake-icons"}

	args, err := buildPatchArgs(cfg, spec)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"--json", "patch", "android",
		"--dart-define=API_URL=https://example.com",
		"--dart-define-from-file=config.json",
		"--public-key-cmd=echo",
		"--",
		"--no-tree-shake-icons",
	}, args)
}

func TestBuildPatchArgs_NewOptions(t *testing.T) {
	cfg := config{
		ReleaseVersion:       "1.2.3+4",
		Track:                "qa",
		RolloutSteps:         "10:1h,50:1d,100",
		RolloutPauseWeekends: true,
		RolloutTimezone:      "America/New_York",
		PatchKey:             "abc123",
		AllowBuildFlagDiffs:  true,
		SplitDebugInfo:       "build/symbols",
		PublicKeyPath:        "keys/public.pem",
		PrivateKeyPath:       "keys/private.pem",
		NativeCache:          true,
		IOSCodesign:          true,
		IOSShareDebugInfo:    true,
	}
	spec := platformSpec{displayName: "iOS", platformArg: "ios"}

	args, err := buildPatchArgs(cfg, spec)
	require.NoError(t, err)

	assert.Equal(t, []string{
		"--json", "patch", "ios",
		"--release-version=1.2.3+4",
		"--track=qa",
		"--rollout-steps=10:1h,50:1d,100",
		"--pause-weekends",
		"--timezone=America/New_York",
		"--patch-key=abc123",
		"--allow-build-flag-diffs",
		"--split-debug-info=build/symbols",
		"--public-key-path=keys/public.pem",
		"--private-key-path=keys/private.pem",
		"--native-cache",
		"--share-debug-info",
	}, args)
}

func TestBuildPatchArgs_RolloutPercentage(t *testing.T) {
	cfg := config{ReleaseVersion: "latest", Track: "stable", RolloutPercentage: "10", IOSShareDebugInfo: true}
	spec := platformSpec{displayName: "Android", platformArg: "android"}

	args, err := buildPatchArgs(cfg, spec)
	require.NoError(t, err)

	// --share-debug-info is iOS-only.
	assert.Equal(t, []string{"--json", "patch", "android", "--release-version=latest", "--track=stable", "--rollout=10"}, args)
}

func TestBuildPatchArgs_PatchGroup(t *testing.T) {
	tests := []struct {
		name           string
		releaseVersion string
		want           []string
	}{
		{
			name:           "latest patches the whole group",
			releaseVersion: "latest",
			want:           []string{"--json", "patch", "android", "--patch-group=beta", "--track=stable"},
		},
		{
			name:           "a specific version patches that member",
			releaseVersion: "1.2.3+4",
			want:           []string{"--json", "patch", "android", "--release-version=1.2.3+4", "--patch-group=beta", "--track=stable"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config{ReleaseVersion: tt.releaseVersion, PatchGroup: "beta", Track: "stable"}
			spec := platformSpec{displayName: "Android", platformArg: "android"}

			args, err := buildPatchArgs(cfg, spec)
			require.NoError(t, err)
			assert.Equal(t, tt.want, args)
		})
	}
}

func TestValidateConfig(t *testing.T) {
	valid := config{ShorebirdToken: "sb_api_abc", ReleaseVersion: "latest", Track: "stable"}

	tests := []struct {
		name    string
		mutate  func(*config)
		wantErr string
	}{
		{name: "valid", mutate: func(*config) {}},
		{name: "empty token", mutate: func(c *config) { c.ShorebirdToken = "" }, wantErr: "empty"},
		{name: "legacy CI token", mutate: func(c *config) { c.ShorebirdToken = "eyJsZWdhY3k=" }, wantErr: "sb_api_"},
		{name: "no release version or group", mutate: func(c *config) { c.ReleaseVersion = "" }, wantErr: "release_version"},
		{name: "group without release version", mutate: func(c *config) { c.ReleaseVersion = ""; c.PatchGroup = "beta" }},
		{
			name:    "percentage and steps",
			mutate:  func(c *config) { c.RolloutPercentage = "10"; c.RolloutSteps = "10:1h,100" },
			wantErr: "rollout_percentage",
		},
		{
			name:    "pause weekends without steps",
			mutate:  func(c *config) { c.RolloutPauseWeekends = true },
			wantErr: "rollout_steps",
		},
		{
			name:    "timezone without steps",
			mutate:  func(c *config) { c.RolloutTimezone = "UTC" },
			wantErr: "rollout_steps",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.mutate(&cfg)
			err := validateConfig(cfg)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestParsePatchEnvelope(t *testing.T) {
	tests := []struct {
		name   string
		stdout string
		want   patchResult
	}{
		{
			name:   "published patch",
			stdout: `{"status":"success","data":{"app_id":"a","track":"stable","rollout_percentage":100.0,"link_key":"abc","patches":[{"platform":"android","release_id":1,"release_version":"1.2.3+4","patch_id":9,"patch_number":7,"link_percentage":null,"already_published":false,"link_result":null}]},"meta":{"version":"1.6.161","command":"patch"}}` + "\n",
			want:   patchResult{releaseVersion: "1.2.3+4", patchNumber: "7"},
		},
		{
			name:   "single-platform dry run",
			stdout: `{"status":"success","data":{"dry_run":true,"app_id":"a","platform":"ios","release_id":1,"release_version":"1.2.3+4","link_percentage":97.5},"meta":{}}`,
			want:   patchResult{releaseVersion: "1.2.3+4"},
		},
		{
			name:   "patch group dry run",
			stdout: `{"status":"success","data":{"dry_run":true,"app_id":"a","patch_group":"beta","patches":[{"platform":"android","release_id":1,"release_version":"1.0.0+1"},{"platform":"android","release_id":2,"release_version":"1.1.0+2"}]},"meta":{}}`,
			want:   patchResult{releaseVersion: "1.1.0+2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := parsePatchEnvelope(tt.stdout)
			require.NoError(t, err)
			assert.Equal(t, tt.want, res)
		})
	}

	t.Run("error envelope", func(t *testing.T) {
		_, err := parsePatchEnvelope(`{"status":"error","error":{"message":"nope"}}`)
		assert.Error(t, err)
	})
	t.Run("not JSON", func(t *testing.T) {
		_, err := parsePatchEnvelope("✅ Published Patch 4!")
		assert.Error(t, err)
	})
}

func TestShorebirdRevision(t *testing.T) {
	root := t.TempDir()
	binPath := filepath.Join(root, "bin", "shorebird")
	require.NoError(t, os.MkdirAll(filepath.Dir(binPath), 0o755))
	require.NoError(t, os.WriteFile(binPath, []byte("#!/bin/sh\n"), 0o755))

	git := func(args ...string) string {
		out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	git("init", "-q")
	git("add", ".")
	git("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-q", "-m", "init")
	want := git("rev-parse", "HEAD")

	rev, err := shorebirdRevision(binPath)
	require.NoError(t, err)
	assert.Equal(t, want[:len(want)-1], rev)
}
