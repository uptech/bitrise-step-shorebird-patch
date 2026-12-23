# Create Shorebird Patch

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
- Asset changes are patchable: when asset patching is enabled for a release, changed Flutter assets
  (`flutter_assets`) are included in the patch automatically (up to 100 MiB; see `assets.ignore`,
  `assets.max_size_bytes` and `assets.warn_size_bytes` in `shorebird.yaml`). Other asset changes, such as
  `Assets.car` or Android `res/`, still can't be patched
- **Dart defines** and **Target** match the release's - Shorebird stops a patch whose `--dart-define`
  values or `--target` differ, unless **Allow build flag diffs?** is enabled
- Your Flutter version matches - patches always build with the Flutter version the target release used;
  there's no way to change it via this Step

Shorebird compares your local build against the stored release artifacts and will refuse to publish if it
detects unpatchable native or asset differences, unless you explicitly override this with **Allow native
diffs?** / **Allow asset diffs?** below. On CI, Apple native diffs that are only layout noise are reported
as warnings rather than blocking the patch.

### Patching multiple platforms

Set **Platform** to `both` to patch iOS and Android in one Step run - each platform is built and published
as its own `shorebird patch` invocation, targeting the same release. Patches built from the same git commit
share one patch number across platforms; set **Patch key** to link them some other way.

### Patch groups

Set **Patch group** to patch every active release in a patch group at once (tag releases into groups with
the Create Shorebird Release Step's **Patch groups** input). Every release in the group is built before
any patch is published, so a failed build publishes nothing. With a patch group, **Target release
version** `latest` patches the whole group; set a specific version to patch only that member.

### Staged rollouts

Set **Rollout percentage** to offer the patch to only part of the track's devices (raise it later with
`shorebird patches rollout` or the Shorebird console), or **Rollout steps** for a timed schedule the
server advances automatically (e.g. `10:1h,50:1d,100`; requires a Shorebird Enterprise plan).

### Patch signing

Releases created by Shorebird CLI 1.6.132 or newer embed a Shorebird-managed signing key by default, and
Shorebird signs their patches for you - no keys are needed here, and passing key inputs for such a release
is refused. Only for a release signed with your own key, set **Public key path** and **Private key path**
(or pass `--public-key-cmd=...` / `--sign-cmd=...` in **Additional parameters**).

### Caching

This Step doesn't cache anything itself. Use Bitrise's
[key-based caching](https://docs.bitrise.io/en/bitrise-ci/dependencies-and-caching/dependencies-and-caching-overview#key-based-caching)
Steps around it instead:
- **Restore Dart Cache** / **Save Dart Cache** for pub packages
- **Restore Gradle Cache** / **Save Gradle Cache** for Android builds
- **Restore Cocoapods Cache** / **Save Cocoapods Cache** for iOS builds
- **Restore Cache** / **Save Cache** for the Shorebird CLI itself (`~/.shorebird`) - optional: a fresh
  install downloads a small prebuilt CLI and only the Flutter version the release was built with

When `~/.shorebird` is restored, the Step runs `shorebird upgrade` instead of re-running the Shorebird
install script, and exports the installed CLI's git revision as `SHOREBIRD_CLI_REVISION`. Include it in
the Save Cache key so the cache is refreshed whenever Shorebird updates:

```yaml
- restore-cache@3:
    inputs:
    - key: shorebird-{{ .OS }}-{{ .Arch }}-
- shorebird-patch@2: {}
- save-cache@1:
    inputs:
    - key: shorebird-{{ .OS }}-{{ .Arch }}-{{ getenv "SHOREBIRD_CLI_REVISION" }}
    - paths: ~/.shorebird
    - is_key_unique: "true"
```

Restore Cache's key acts as a prefix, so it restores the most recently saved Shorebird cache.

### Patch performance

Patching has no performance effect on Android. On iOS and macOS, code that hasn't changed since the
release still runs at full native speed; only the changed code runs through a Dart interpreter (slower).
This is typically undetectable except in performance-sensitive code paths - consider publishing to the
`staging` track first (**Deployment track**) to test before promoting to `stable`. iOS patches that link
less than 20% of their code fail by default; tune this with **Minimum link percentage**.

### Managing patches after publishing

This Step only publishes new patches. To list, inspect, promote, change the track of,
roll out, or roll back existing patches, use the `shorebird patches` CLI commands directly, or the
[Shorebird console](https://console.shorebird.dev).

### Configuring the Step
1. In **Project Location** the root directory of your Flutter project is automatically filled out. It must
   contain a `shorebird.yaml` (created by running `shorebird init` locally and committing the result) -
   this Step fails fast with a clear error if it's missing.
2. Set **Shorebird API token** to a Shorebird Console API key (starts with `sb_api_`), stored as a
   Bitrise Secret.
3. Set **Target release version** to the release this patch targets (`latest` for the most recently
   updated release) - or **Patch group** - and **Platform**.
4. Configure **Deployment track**, **Flavor**, and any iOS-specific options as needed.

### Troubleshooting

If `shorebird patch` reports native or asset diffs you believe are false positives, double check you're
patching against the correct **Target release version** and **Flavor** before reaching for **Allow native
diffs?** / **Allow asset diffs?** - publishing a patch with real native/asset changes can crash the app on
devices that install it. If it reports build flag diffs, make **Dart defines** / **Target** match the
release's rather than enabling **Allow build flag diffs?**.

### Useful links
- [Shorebird](https://shorebird.dev)
- [Creating a patch](https://docs.shorebird.dev/code-push/patch/)
- [Managing patches](https://docs.shorebird.dev/code-push/patch/#manage-patches)
- [Shorebird FAQ](https://docs.shorebird.dev/code-push/faq/)

</details>

## 🧩 Get started

Add this step directly to your workflow in the [Bitrise Workflow Editor](https://docs.bitrise.io/en/bitrise-ci/workflows-and-pipelines/steps/adding-steps-to-a-workflow.html).

You can also run this step directly with [Bitrise CLI](https://github.com/bitrise-io/bitrise).

### Examples

Publish a patch for the latest release to the staging track, to test before promoting it to stable.
`SHOREBIRD_TOKEN` is a Secret holding a Shorebird Console API key:

```yaml
steps:
- git-clone@8: {}
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - track: staging
```

Patch a specific release of one flavor on Android, straight to stable:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - platform: android
    - flavor: prod
    - release_version: 1.2.3+45
    - track: stable
```

Roll a patch out gradually, starting with 10% of devices:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - track: stable
    - rollout_percentage: "10"
```

Patch every active release in a patch group:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - patch_group: white-label
    - track: stable
```

Check that a patch builds without publishing it:

```yaml
- git::https://github.com/uptech/bitrise-step-shorebird-patch.git@2.0.0:
    inputs:
    - shorebird_token: $SHOREBIRD_TOKEN
    - dry_run: "true"
```


## ⚙️ Configuration

<details>
<summary>Inputs</summary>

| Key | Description | Flags | Default |
| --- | --- | --- | --- |
| `project_location` | The root dir of your Flutter project. Must contain a `shorebird.yaml` (created by running `shorebird init` locally and committing the result) - the Step fails with a clear error if it's missing. | required | `$BITRISE_SOURCE_DIR` |
| `shorebird_token` | Exported as the `SHOREBIRD_TOKEN` env var before invoking the Shorebird CLI. The Step fails fast if this is empty or isn't an API key (API keys start with `sb_api_`; legacy `shorebird login:ci` tokens are no longer accepted by the Shorebird CLI).  Create an API key in the Shorebird Console under Account -> API Keys, store it as a Bitrise Secret (mark it sensitive), and reference it here, e.g. `$SHOREBIRD_TOKEN`. | required, sensitive |  |
| `platform` | The selected platform will be patched, or both iOS and Android if you select both. | required | `both` |
| `release_version` | Maps to `--release-version`. With **Patch group** set, `latest` patches every active release in the group, and a specific version patches only that member of the group. Can only be left empty when **Patch group** is set. |  | `latest` |
| `patch_group` | Maps to `--patch-group`. Every release in the group is built before any patch is published, so a failed build publishes nothing. See "Patch groups" above. |  |  |
| `flavor` | Maps to `--flavor`. |  |  |
| `target` | Maps to `-t`/`--target`, e.g. `lib/main_prod.dart`. |  |  |
| `track` | Maps to `--track`. Use `staging` to publish to a staging track first, so you can test the patch before promoting it to `stable`. Custom track names are also accepted. | required | `stable` |
| `rollout_percentage` | Maps to `--rollout`. A number greater than 0 and at most 100, with at most two decimal places. Raise it later with `shorebird patches rollout` or the Shorebird console. Can't be combined with **Rollout steps**. |  |  |
| `rollout_steps` | Maps to `--rollout-steps`. `<percentage>:<duration>` steps ending at `100` with no duration; durations are whole minutes, hours or days (`30m`, `12h`, `2d`). The server advances the rollout step by step. Can't be combined with **Rollout percentage**. |  |  |
| `rollout_pause_weekends` | Maps to `--pause-weekends`. Only applies with **Rollout steps**. | required | `false` |
| `rollout_timezone` | Maps to `--timezone`. Only applies with **Rollout steps**. |  |  |
| `patch_key` | Maps to `--patch-key`. Leave empty to link patches by git commit (the Shorebird CLI's default), so iOS and Android patches built from the same commit share one patch number. |  |  |
| `dry_run` | Maps to `-n`/`--dry-run`. | required | `false` |
| `allow_asset_diffs` | Maps to `--allow-asset-diffs`. When asset patching is enabled for a release, Flutter assets are patched automatically, so this only applies to unsupported platforms, older Flutter releases, or non-`flutter_assets` changes (such as `Assets.car` or Android `res/`). | required | `false` |
| `allow_native_diffs` | Maps to `--allow-native-diffs`. | required | `false` |
| `allow_build_flag_diffs` | Maps to `--allow-build-flag-diffs`. A patch built with different values may fail to link or change code the release runs. | required | `false` |
| `dart_define_list` | Separate multiple defines with a newline, e.g.: ``` API_URL=https://example.com ENABLE_FOO=true ``` |  |  |
| `dart_define_file_list` | Separate multiple file paths with a newline. |  |  |
| `split_debug_info` | Maps to `--split-debug-info=<dir>`. |  |  |
| `public_key_path` | Maps to `--public-key-path`. Leave empty for releases signed with a Shorebird-managed key (the default since Shorebird CLI 1.6.132) - Shorebird refuses key inputs for those. See "Patch signing" above. |  |  |
| `private_key_path` | Maps to `--private-key-path`. Leave empty for releases signed with a Shorebird-managed key. Use `--sign-cmd=...` in **Additional parameters** to sign with a command instead. |  |  |
| `native_cache` | Maps to `--native-cache`. Ignored by Shorebird on Flutter versions that don't support it. | required | `false` |
| `additional_params` | Appended directly to the `shorebird patch` invocation. Use this for advanced/rarely-needed flags this Step doesn't have a dedicated input for, e.g. `--public-key-cmd=...`, `--sign-cmd=...`, `--show-dex-diff`. |  |  |
| `ios_codesign` | Maps to --codesign (true) / --no-codesign (false) | required | `true` |
| `ios_codesign_identity` | Override codesign identity in .flutter_settings. |  |  |
| `ios_export_method` | Maps to `--export-method`. Leave empty to use Shorebird's own default. |  |  |
| `ios_export_options_plist` | Maps to `--export-options-plist`. |  |  |
| `ios_min_link_percentage` | Maps to `--min-link-percentage`. Leave empty for Shorebird's default (20). |  |  |
| `ios_share_debug_info` | Maps to `--share-debug-info`, whatever your organization's setting. Useful when reporting a patch issue to Shorebird. | required | `false` |
| `ios_additional_params` | Raw `flutter build` args, appended after a literal `--` separator to the iOS invocation. |  |  |
| `android_additional_params` | Raw `flutter build` args, appended after a literal `--` separator to the Android invocation. |  |  |
| `is_debug_mode` | If debug mode is enabled, the step will print verbose logs | required | `false` |
</details>

<details>
<summary>Outputs</summary>

| Environment Variable | Description |
| --- | --- |
| `SHOREBIRD_RELEASE_VERSION` | The release version this patch targeted, read from the Shorebird CLI's `--json` output (with a patch group, the last release patched). If that can't be parsed, it's best-effort scraped from the CLI's logs, and may be empty. |
| `SHOREBIRD_PATCH_NUMBER` | The newly created patch number, read from the Shorebird CLI's `--json` output. If that can't be parsed, it's best-effort scraped from the CLI's logs, and may be empty. Always empty when `dry_run` is enabled (a dry run never actually creates a patch). |
| `SHOREBIRD_CLI_REVISION` | Git revision of the Shorebird CLI used for the patch. Changes with every Shorebird update, so use it in a Save Cache key for `~/.shorebird` - see "Caching" above. |
</details>

## 🙋 Contributing

We welcome [pull requests](https://github.com/uptech/bitrise-step-shorebird-patch/pulls) and [issues](https://github.com/uptech/bitrise-step-shorebird-patch/issues) against this repository.

For pull requests, work on your changes in a forked repository and use the Bitrise CLI to [run step tests locally](https://docs.bitrise.io/en/bitrise-ci/bitrise-cli/running-your-first-local-build-with-the-cli.html).

Learn more about developing steps:

- [Create your own step](https://docs.bitrise.io/en/bitrise-ci/workflows-and-pipelines/developing-your-own-bitrise-step/developing-a-new-step.html)
