# Shorebird Patch

[![Step changelog](https://shields.io/github/v/release/uptech/bitrise-step-shorebird-patch?include_prereleases&label=changelog&color=blueviolet)](https://github.com/uptech/bitrise-step-shorebird-patch/releases)

Publishes a Shorebird OTA code push patch for an existing release.

<details>
<summary>Description</summary>

Runs [`shorebird patch`](https://docs.shorebird.dev/code-push/patch/) to publish an OTA update to an
existing Shorebird release. This Step never produces a build artifact and never uploads anything to an
app store - it only pushes a small code diff to Shorebird's servers.

### Pre-patch checklist

Before patching, make sure:
- There are no native code changes since the release you're patching (native code cannot be included in
  a patch)
- There are no asset changes since that release (assets cannot be included in a patch either)
- Your Flutter version matches - patches always build with the Flutter version the target release used;
  there's no way to change it via this Step

Shorebird compares your local build against the stored release artifacts and will refuse to publish if it
detects native or asset differences, unless you explicitly override this with **Allow native diffs?** /
**Allow asset diffs?** below.

### Patching multiple platforms

Set **Platform** to `both` to patch iOS and Android in one Step run - each platform is built and published
as its own `shorebird patch` invocation, targeting the same release.

### Patch performance

Patching has no performance effect on Android. On iOS and macOS, code that hasn't changed since the
release still runs at full native speed; only the changed code runs through a Dart interpreter (slower).
This is typically undetectable except in performance-sensitive code paths - consider publishing to the
`staging` track first (**Deployment track**) to test before promoting to `stable`.

### Managing patches after publishing

This Step only publishes new patches. To list, inspect, promote, or change the track of existing patches,
use the `shorebird patches` CLI commands directly, or the [Shorebird console](https://console.shorebird.dev).

### Configuring the Step
1. In **Project Location** the root directory of your Flutter project is automatically filled out. It must
   contain a `shorebird.yaml` (created by running `shorebird init` locally and committing the result) -
   this Step fails fast with a clear error if it's missing.
2. Set **Shorebird API token** to a Shorebird Console API key, stored as a Bitrise Secret.
3. Set **Target release version** to the release this patch targets (`latest` for the most recently
   created release), and **Platform**.
4. Configure **Deployment track**, **Flavor**, and any iOS-specific options as needed.

### Troubleshooting

If `shorebird patch` reports native or asset diffs you believe are false positives, double check you're
patching against the correct **Target release version** and **Flavor** before reaching for **Allow native
diffs?** / **Allow asset diffs?** - publishing a patch with real native/asset changes can crash the app on
devices that install it.

### Useful links
- [Shorebird](https://shorebird.dev)
- [Creating a patch](https://docs.shorebird.dev/code-push/patch/)
- [Managing patches](https://docs.shorebird.dev/code-push/patch/#manage-patches)
- [Shorebird FAQ](https://docs.shorebird.dev/code-push/faq/)

</details>

## 🧩 Get started

Add this step directly to your workflow in the [Bitrise Workflow Editor](https://docs.bitrise.io/en/bitrise-ci/workflows-and-pipelines/steps/adding-steps-to-a-workflow.html).

You can also run this step directly with [Bitrise CLI](https://github.com/bitrise-io/bitrise).

## ⚙️ Configuration

<details>
<summary>Inputs</summary>

| Key | Description | Flags | Default |
| --- | --- | --- | --- |
| `project_location` | The root dir of your Flutter project. Must contain a `shorebird.yaml` (created by running `shorebird init` locally and committing the result) - the Step fails with a clear error if it's missing. | required | `$BITRISE_SOURCE_DIR` |
| `shorebird_token` | Exported as the `SHOREBIRD_TOKEN` env var before invoking the Shorebird CLI. The Step fails fast if this is empty.  Create an API key in the Shorebird Console under Account -> API Keys, and store it as a Bitrise Secret (mark it sensitive). | required, sensitive | `$SHOREBIRD_TOKEN` |
| `platform` | The selected platform will be patched, or both iOS and Android if you select both. | required | `both` |
| `release_version` | Maps to `--release-version`. | required | `latest` |
| `flavor` | Maps to `--flavor`. |  |  |
| `target` | Maps to `-t`/`--target`, e.g. `lib/main_prod.dart`. |  |  |
| `track` | Maps to `--track`. Use `staging` to publish to a staging track first, so you can test the patch before promoting it to `stable`. | required | `stable` |
| `dry_run` | Maps to `-n`/`--dry-run`. | required | `false` |
| `allow_asset_diffs` | Maps to `--allow-asset-diffs`. | required | `false` |
| `allow_native_diffs` | Maps to `--allow-native-diffs`. | required | `false` |
| `dart_defines` | Separate multiple defines with a newline, e.g.: ``` API_URL=https://example.com ENABLE_FOO=true ``` |  |  |
| `dart_define_files` | Separate multiple file paths with a newline. |  |  |
| `additional_params` | Appended directly to the `shorebird patch` invocation. Use this for advanced/rarely-needed flags this Step doesn't have a dedicated input for, e.g. `--private-key=...`, `--public-key-cmd=...`, `--sign-cmd=...`. |  |  |
| `ios_codesign` | Maps to --codesign (true) / --no-codesign (false) | required | `true` |
| `ios_codesign_identity` | Override codesign identity in .flutter_settings. |  |  |
| `ios_export_method` | Maps to `--export-method`. Leave empty to use Shorebird's own default. |  |  |
| `ios_export_options_plist` | Maps to `--export-options-plist`. |  |  |
| `ios_min_link_percentage` | Maps to `--min-link-percentage`. iOS only. |  |  |
| `ios_additional_params` | Raw `flutter build` args, appended after a literal `--` separator to the iOS invocation. |  |  |
| `android_additional_params` | Raw `flutter build` args, appended after a literal `--` separator to the Android invocation. |  |  |
| `cache_level` | If enabled, will cache: - pub packages - Android (gradle) cache - Carthage / Cocoapods dependencies - the installed Shorebird CLI (`~/.shorebird`) | required | `all` |
| `is_debug_mode` | If debug mode is enabled, the step will print verbose logs | required | `false` |
</details>

<details>
<summary>Outputs</summary>

| Environment Variable | Description |
| --- | --- |
| `SHOREBIRD_RELEASE_VERSION` | The release version this patch targeted. Best-effort parsed from the Shorebird CLI's stdout/stderr - may be empty if parsing fails, since Shorebird does not currently offer a machine-readable output format for `patch`. |
| `SHOREBIRD_PATCH_NUMBER` | The newly created patch number. Best-effort parsed from the Shorebird CLI's stdout/stderr - may be empty if parsing fails, or if `dry_run` was enabled (a dry run never actually creates a patch). |
</details>

## 🙋 Contributing

We welcome [pull requests](https://github.com/uptech/bitrise-step-shorebird-patch/pulls) and [issues](https://github.com/uptech/bitrise-step-shorebird-patch/issues) against this repository.

For pull requests, work on your changes in a forked repository and use the Bitrise CLI to [run step tests locally](https://docs.bitrise.io/en/bitrise-ci/bitrise-cli/running-your-first-local-build-with-the-cli.html).

Learn more about developing steps:

- [Create your own step](https://docs.bitrise.io/en/bitrise-ci/workflows-and-pipelines/developing-your-own-bitrise-step/developing-a-new-step.html)

Made with 💜 by Uptech Studio