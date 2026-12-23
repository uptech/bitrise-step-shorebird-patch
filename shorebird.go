package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/bitrise-io/go-utils/command"
	"github.com/bitrise-io/go-utils/log"
)

const shorebirdInstallScript = `curl --proto '=https' --tlsv1.2 -sSf https://raw.githubusercontent.com/shorebirdtech/install/main/install.sh | bash`

func shorebirdBinPath() string {
	return filepath.Join(os.Getenv("HOME"), ".shorebird", "bin", "shorebird")
}

// ensureShorebirdCLI returns a path to a working shorebird binary, either already on PATH, restored
// from a Bitrise cache (~/.shorebird, when a Restore Cache Step restored it from a previous run), or
// freshly installed via Shorebird's official install script.
func ensureShorebirdCLI() (string, error) {
	if p, err := exec.LookPath("shorebird"); err == nil {
		log.Donef("- Using shorebird CLI already on PATH: %s", p)
		return p, nil
	}

	binPath := shorebirdBinPath()
	if fi, err := os.Stat(binPath); err == nil && !fi.IsDir() {
		log.Donef("- Using cached shorebird CLI at %s", binPath)
		upgradeShorebirdCLI(binPath)
		return binPath, nil
	}

	log.Printf("Shorebird CLI not found, installing...")
	cmd := command.New("bash", "-c", shorebirdInstallScript).SetStdout(os.Stdout).SetStderr(os.Stderr)
	log.Donef("$ %s", cmd.PrintableCommandArgs())
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("install shorebird CLI: %w", err)
	}

	if _, err := os.Stat(binPath); err != nil {
		return "", fmt.Errorf("shorebird binary not found at %s after install: %w", binPath, err)
	}
	log.Donef("- Installed shorebird CLI at %s", binPath)
	return binPath, nil
}

// upgradeShorebirdCLI brings a Shorebird CLI restored from cache up to date, so a cached install picks up
// new Shorebird releases just like a fresh install would. Failures are non-fatal: the cached version still
// works, it's just not the latest.
func upgradeShorebirdCLI(binPath string) {
	log.Printf("Upgrading cached shorebird CLI...")
	cmd := command.New(binPath, "upgrade").SetStdout(os.Stdout).SetStderr(os.Stderr)
	log.Donef("$ %s", cmd.PrintableCommandArgs())
	if err := cmd.Run(); err != nil {
		log.Warnf("Failed to upgrade shorebird CLI, continuing with the cached version: %s", err)
	}
}

// shorebirdRevision returns the git commit the Shorebird install is checked out at (Shorebird's install
// script clones the shorebird repo, with the binary at <root>/bin/shorebird). It changes with every
// Shorebird update, so it's exported for use in cache keys.
func shorebirdRevision(shorebirdBin string) (string, error) {
	resolved, err := filepath.EvalSymlinks(shorebirdBin)
	if err != nil {
		return "", fmt.Errorf("resolve shorebird binary path: %w", err)
	}
	root := filepath.Dir(filepath.Dir(resolved))

	out, err := command.New("git", "-C", root, "rev-parse", "HEAD").RunAndReturnTrimmedOutput()
	if err != nil {
		return "", fmt.Errorf("get git revision of %s: %s: %w", root, out, err)
	}
	return out, nil
}

// verifyShorebirdProject checks that a shorebird.yaml exists at the project root, failing fast with a
// clear, actionable error message otherwise (shorebird patch would fail anyway, but with a less helpful
// message).
func verifyShorebirdProject(projectLocation string) error {
	shorebirdYamlPath := filepath.Join(projectLocation, "shorebird.yaml")
	if _, err := os.Stat(shorebirdYamlPath); err != nil {
		return fmt.Errorf("shorebird.yaml not found in %s. Run `shorebird init` locally and commit the generated shorebird.yaml to your repo before using this Step", projectLocation)
	}
	return nil
}

// runShorebirdCommand runs the shorebird CLI with the given args, streaming stdout/stderr live to the
// console while also capturing each stream separately. Under `--json`, stdout carries only the JSON
// envelope and all human-readable progress output goes to stderr.
func runShorebirdCommand(shorebirdBin, dir string, args []string) (stdout, stderr string, err error) {
	var outBuf, errBuf bytes.Buffer
	cmd := command.New(shorebirdBin, args...).
		SetDir(dir).
		SetStdout(io.MultiWriter(os.Stdout, &outBuf)).
		SetStderr(io.MultiWriter(os.Stderr, &errBuf))

	log.Donef("$ %s", cmd.PrintableCommandArgs())
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// patchEnvelope is the `shorebird --json patch` output. Its data holds the published `patches` (one per
// platform and, with a patch group, per release), or for a dry run either the patch that would be published
// inline or a `patches` list of them.
type patchEnvelope struct {
	Status string `json:"status"`
	Data   struct {
		DryRun         bool         `json:"dry_run"`
		ReleaseVersion string       `json:"release_version"`
		Patches        []patchEntry `json:"patches"`
	} `json:"data"`
}

type patchEntry struct {
	Platform       string `json:"platform"`
	ReleaseVersion string `json:"release_version"`
	PatchNumber    int    `json:"patch_number"`
}

type patchResult struct {
	releaseVersion string
	patchNumber    string
}

// parsePatchEnvelope parses the JSON envelope `shorebird --json patch` writes to stdout. When several patches
// were published, the last one wins (patches built from the same commit share one patch number).
func parsePatchEnvelope(stdout string) (patchResult, error) {
	var env patchEnvelope
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &env); err != nil {
		return patchResult{}, fmt.Errorf("parse shorebird JSON output: %w", err)
	}
	if env.Status != "success" {
		return patchResult{}, fmt.Errorf("shorebird JSON output has status %q", env.Status)
	}

	res := patchResult{releaseVersion: env.Data.ReleaseVersion}
	if n := len(env.Data.Patches); n > 0 {
		p := env.Data.Patches[n-1]
		res.releaseVersion = p.ReleaseVersion
		if !env.Data.DryRun && p.PatchNumber > 0 {
			res.patchNumber = strconv.Itoa(p.PatchNumber)
		}
	}
	return res, nil
}

var (
	ansiRe           = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	releaseVersionRe = regexp.MustCompile(`(?i)Release Version:\s*(\S+)`)
	// Confirmed against a real `shorebird patch` run: on success the CLI prints "✅ Published
	// Patch 5!" (no colon, a trailing "!").
	patchNumberRe = regexp.MustCompile(`(?i)Published Patch\s+(\d+)`)
)

// parseShorebirdOutput best-effort scrapes a release version and/or patch number out of the Shorebird
// CLI's human-readable output. It's only a fallback for when the --json envelope can't be parsed, so
// callers must treat an empty result as "not found", never as an error.
func parseShorebirdOutput(output string) (releaseVersion, patchNumber string) {
	clean := ansiRe.ReplaceAllString(output, "")
	if m := releaseVersionRe.FindStringSubmatch(clean); len(m) == 2 {
		releaseVersion = strings.TrimSpace(m[1])
	}
	if m := patchNumberRe.FindStringSubmatch(clean); len(m) == 2 {
		patchNumber = strings.TrimSpace(m[1])
	}
	return
}
