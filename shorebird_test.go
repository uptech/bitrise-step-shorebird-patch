package main

import (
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
		"patch", "ios",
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
		"patch", "android",
		"--dart-define=API_URL=https://example.com",
		"--dart-define-from-file=config.json",
		"--public-key-cmd=echo",
		"--",
		"--no-tree-shake-icons",
	}, args)
}
