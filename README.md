# Durin CLI

Run `durin` to choose login or signup, complete organization onboarding, choose an
agent, and authorize that organization's Durin MCP. Setup verifies the saved MCP
bridge, installs Durin skills, and offers local hook configuration before recommending that you reopen the selected harness. It never starts an
agent conversation. Agent selection is interactive; `--agent` and `-a` are rejected.

Requires an unlocked OS credential store. The CLI is a single native executable
written in Go. This repository contains the standalone CLI and the client
contracts it consumes.

## Product boundaries

Use the CLI to connect an agent to your organization's governed MCP tools. The
separately installed Durin Endpoint Client checks supported tool activity on a Mac.
You can use either client independently, or configure both for the same organization.

| Responsibility   | CLI and Durin gateway                                                                                                    | Durin Endpoint Client                                                                                                                               |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tool access      | The CLI configures an MCP bridge and invokes tools; the gateway checks access, policy and required independent approval. | Local policies record violations. Default rules flag activity; an optional custom checker can reject a call through a supported harness hook.       |
| Authorization    | Account login and organization-specific MCP consent establish the CLI profile and tool grant.                            | Separate device enrollment authorizes organization reporting; it does not grant MCP tool access.                                                    |
| Harness coverage | Setup adapters for Claude Code, Codex, Cursor, Windsurf, OpenCode, Gemini CLI, Copilot CLI, pi, Kiro and custom harnesses. | Local Claude Code and Codex activity; Codex desktop hook execution remains unverified. CLI support for a harness does not imply Endpoint coverage.  |
| Data sent        | Invoked tool arguments go to the selected Durin gateway and, on execution, the provider.                                 | Organization reporting sends violation metadata, not commands, arguments, paths, prompts or transcripts. Without enrollment, violations stay local. |

Gateway authorization applies to requests routed through Durin. Unrelated shell
commands, file operations and direct provider connections are outside that boundary.
A gateway-authorized call can still trigger an Endpoint violation: the two checks
answer different questions. An Endpoint flag is not a gateway denial, and an absence
of flags does not authorize a tool call.

CLI onboarding does not install the native Endpoint app or enroll a device. It can
install agent hooks that invoke an existing supported Endpoint helper or a custom
local checker. Endpoint sign-in does not configure a CLI profile. Their grants and credentials are separate; choose the
intended organization in each client. `durin verify` checks the selected profile's
authenticated MCP catalog, not Endpoint enrollment, hook execution or device health.
The CLI's `durin mcp endpoint` command prints an MCP resource URL; it does not start
or configure the native Endpoint Client.

## Install

Run `npx @accessdurin/cli`, or install the executable with
`npm install --global @accessdurin/cli`. The npm package is a small launcher that
runs the native executable from a per-platform package; Node 18 or later is needed
only to start it. Homebrew, Debian/Ubuntu packages, a Windows per-user installer,
and portable archives are covered in the [distribution documentation](docs/distribution.md).
Each channel offers only the releases published to it.

## Run from this repository

Use Go 1.27 or later, as declared in `go.mod`:

```sh
git clone https://github.com/accessdurin/cli.git
cd cli
go build -o durin ./cmd/durin
./durin --help
./durin
```

macOS builds need cgo for the Keychain; Go enables it by default when Xcode's
Command Line Tools are installed. Linux and
Windows builds are pure Go and also work with `CGO_ENABLED=0`. The examples below
use `durin` for this executable. To install a local build, copy it to a directory
on your PATH. Setup copies the executable into the profile directory, so agents do
not depend on the checkout. Publishing this Git repository alone does not make the
package available on npm.
The default app origin is `https://app.durin.security`. That deployment must have
AuthKit CLI authentication and MCP authorization configured before onboarding works.
Setup accepts each host it is given only if the selected app uses it. The fixed hosts and any selected organization MCP endpoint are allowed only on the
default HTTPS port (443, written out or not, except in an issuer, which must leave
it out), and the app's own host only on the
app's port:

| app                      | MCP endpoint             | MCP sign-in server                       | account sign-in issuer                   | account sign-in service |
| ------------------------ | ------------------------ | ---------------------------------------- | ---------------------------------------- | ----------------------- |
| `app.durin.security`     | `mcp.durin.cloud`       | `auth.getdurin.com`                      | `auth.durin.security`                    | `api.workos.com`        |
| `moria.app.durin.security` | `moria.durin.cloud` | `resilient-tiger-64-staging.authkit.app` | `resilient-tiger-64-staging.authkit.app` | `api.workos.com`        |

- **Organization MCP endpoints.** The production app accepts an organization
  label under `durin.cloud`. The staging app accepts one label under
  `moria.durin.cloud`. MCP requests are limited to the specific endpoint host
  returned by the workspace and its verified issuer.
- **Issuers are exact.** On these two apps, each sign-in server and account
  sign-in issuer must be written exactly as the origin in the table, such as
  `https://auth.getdurin.com`, with at most one trailing slash. Anything else is
  refused, even when it parses to the same address: uppercase, a port (even
  `:443`), a path, query, fragment or user name, or an encoded or unusual
  spelling. durin saves and uses it as `https://<host>`, without the slash, as
  the sign-in server names itself.
- **The app's own host.** These two apps also accept their own host as the MCP
  endpoint and the account sign-in service, but never as a sign-in server or
  account sign-in issuer. So production refuses `https://app.durin.security` as its
  account issuer.
- **Trailing dot.** The `--app-url` host is matched without one trailing dot, so
  `https://app.durin.security.` follows production's rules and is never treated as
  self-hosted. A host with more than one trailing dot, such as
  `https://app.durin.security..`, is refused.
- **Self-hosted apps.** Any other `--app-url` is a self-hosted deployment. It must
  serve every role from its own host, with one exception: its account sign-in
  issuer may instead be a WorkOS issuer. That is an HTTPS address on exactly
  `api.workos.com`, or on any single-label AuthKit tenant such as
  `acme.authkit.app` (not `authkit.app` itself or deeper names).
- **WorkOS for self-hosted apps.** durin doesn't pin which AuthKit tenant a
  self-hosted app uses, so any single-label `*.authkit.app` issuer lets setup reach
  `api.workos.com` as its account sign-in service. With any other account issuer,
  a self-hosted deployment never contacts `api.workos.com`.
- **Loopback.** Loopback hosts need `--dev`, both as an MCP or sign-in host and as
  the `--app-url`. That covers `localhost` and its subdomains, all of
  `127.0.0.0/8`, `[::1]`, IPv4-mapped `[::ffff:127.x.x.x]` in any spelling, and
  `0.0.0.0` and `[::]`, ignoring case and one trailing dot.
- **When hosts are checked.** The account hosts come from the app's
  `/auth/cli/config` and are checked before device sign-in starts. Saved profiles
  are checked again whenever they load; one that points elsewhere is refused until
  you run `durin` to sign in again.
- **Every request.** Each request is checked against these hosts before anything
  is sent, including the token, registration and revocation endpoints that the
  sign-in server's metadata names and any metadata address an MCP server's `401`
  answer points to. Redirects are never followed.
- **What each step reaches.** Setup reaches only the app, its MCP endpoint and
  sign-in server, and its account sign-in service. A saved profile reaches only
  its MCP endpoint and sign-in server. durin refuses any other host and names it
  in the error.

## Skills, hooks, and operating-system packages

Interactive setup installs five portable skills from a pinned snapshot of
[accessdurin/skills](https://github.com/accessdurin/skills). It also offers local
pre-tool hooks using an installed supported Endpoint helper or a selected custom
checker, and a post-tool hook that reports calls to MCP servers running on your
computer, with their arguments, unless Durin Endpoint covers that harness. See [agent setup](docs/agent-setup.md) for the setup prompt, supported
harnesses, custom descriptors, preservation rules, and hook/reporting boundaries.

Setup also registers a capture-only handler for every other hook event the
harness supports and, if you agree (the default is no), installs the
**observer**, a per-user background service
that receives those events, notices connections to AI providers (OpenAI,
Anthropic, OpenRouter), and keeps an encrypted, size- and age-bounded capture on
this machine. Nothing it captures leaves the machine. See
[hooks and the observer](docs/hooks-and-observer.md) for what is captured, where,
for how long, and how to purge or remove it.

[Distribution documentation](docs/distribution.md) covers Homebrew, Debian/Ubuntu
packages, Windows per-user installation, portable archives, and the release workflow.
Those channels require publishing their matching release; this repository does not
publish packages merely by adding packaging files.

## Claude Code plugin

The [Durin plugin](plugins/durin/README.md) adds `/durin:setup`, `/durin:verify`,
and `/durin:tools` skills to Claude Code. It uses this CLI's existing organization
profiles and MCP bridge. Install from the Durin-owned marketplace in Claude Code:

```text
/plugin marketplace add accessdurin/cli
/plugin install durin@accessdurin
```

See the [directory submission guide](docs/claude-directory-submission.md) for
Anthropic's source fields, validation, and publisher review steps. The npm CLI
package and Claude plugin are distributed separately.

## Onboarding

1. Choose **Log in** or **Create an account**. Authorize the displayed device code
   in the browser. The CLI waits for the provider's verified response.
2. Select a verified organization, or create one if you have no memberships.
3. Answer the organization's required questions in the CLI. Complete payment setup
   in the browser when requested; the CLI waits for payment and tenant readiness.
4. Choose Claude Code, Codex, Cursor, Windsurf, OpenCode, Gemini CLI, Copilot CLI, pi, Kiro, or a custom harness. Install the harness first.
5. Authorize that organization's MCP in the browser. This consent is separate from
   your account login. The CLI checks the saved bridge and authenticated tool catalog.
6. Install the bundled Durin skills and choose an installed Endpoint helper, a custom local checker, or continuing without pre-tool checks; capture hooks and the observer are installed either way. Choose whether to report calls to local MCP servers to your organization. Reopen your chosen harness when setup finishes. An empty catalog is reported as
   connected with no tools; ask an administrator to enable a connection or grant access.

`durin login`, `durin signup`, and `durin install` start or resume the same journey.
Resume reauthenticates your account and reloads server-owned onboarding progress.
It does not trust a saved completion flag. No pasted endpoint or token is required.

## Commands and flags

| Command                                                             | Purpose                                                                       |
| ------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `durin`                                                             | Choose login/signup and complete onboarding                                   |
| `durin login` / `durin signup` / `durin install`                    | Start or resume interactive setup                                             |
| `durin verify`                                                      | Verify the selected profile's authenticated MCP catalog                       |
| `durin profiles list`                                               | List saved organization profiles                                              |
| `durin profiles use <id>`                                           | Select the terminal's active profile                                          |
| `durin tools list`                                                  | Print the authorized tool catalog as JSON                                     |
| `durin tools inspect <name>`                                        | Print a tool's native schema                                                  |
| `durin tools call <name> --input <file\|-> --idempotency-key <key>` | Invoke a governed tool                                                        |
| `durin mcp serve`                                                   | Start a noninteractive stdio bridge                                           |
| `durin mcp endpoint`                                                | Print the personal endpoint for a direct MCP client                           |
| `durin hooks status`                                                | Inspect local checker and hook configuration; execution remains unverified    |
| `durin hooks run --harness <id> [--event <name>]`                   | Handle a harness hook event (JSON on stdin): check or capture                 |
| `durin hooks report --harness <id>`                                 | Report a local MCP tool call from a post-tool hook (JSON on stdin)            |
| `durin hooks flush`                                                 | Send reported local MCP tool calls waiting on this computer                   |
| `durin observer status`                                             | Show the observer service, its counters and the capture                       |
| `durin observer install` / `remove`                                 | Install or remove the per-user observer service                               |
| `durin observer purge` / `export`                                   | Delete the capture, or print it decrypted as JSON lines                       |
| `durin observe`                                                     | Run the observer in the foreground (what the service runs)                    |
| `durin logout`                                                      | Revoke the selected MCP grant where supported and clear its local credentials |

| Flag                      | Applies to                                                               |
| ------------------------- | ------------------------------------------------------------------------ |
| `--profile <id>`          | `verify`, `logout`, `tools …`, `mcp …`; otherwise use the active profile |
| `--config-dir <path>`     | All commands; default `~/.config/durin`; yours, no group/other access    |
| `--input <file\|->`       | `tools call`; a JSON object, at most 1 MiB; `-` reads stdin              |
| `--idempotency-key <key>` | Required for `tools call`; retain it on retries                          |
| `--approval-id <id>`      | `tools call`; resume the exact independently approved operation          |
| `--force`                 | `logout`; clear local credentials and lift the block if revocation fails |
| `--app-url <origin>`      | Interactive setup; use another HTTPS Durin deployment                    |
| `--dev`                   | Interactive setup; allow loopback hosts, including guarded HTTP          |
| `-h`, `--help`            | Show usage                                                               |

Unknown, misplaced, and extra arguments fail instead of being silently ignored.
Interactive setup requires a terminal. Scripts should always select `--profile`.

```sh
durin tools list --profile <profile-id>
durin tools inspect sandbox__read_document --profile <profile-id>
printf '%s' '{"resource":"engineering/handbook"}' | durin tools call sandbox__read_document \
  --profile <profile-id> --input - --idempotency-key handbook-read-1
```

Tool results retain their native content, structured output and errors. A tool error
produces exit status 1. After an approval-required response, obtain independent
approval in Durin, then repeat the same arguments and idempotency key with
`--approval-id`. An uncertain response is never retried automatically with a new key.

CLI tool listings and calls include only tools whose names are inert shell arguments:
up to 128 letters, digits, `_`, `.`, `:`, `/`, and `-`, starting with a letter, digit,
or `_`. `durin verify` counts only these tools. The stdio bridge, and the tool count
shown at the end of setup, still use the complete native catalog.

## Agent configuration

All adapters configure the CLI's stdio bridge. Entries are named
`durin-<first 12 characters of profile ID>` and pin the complete organization profile.
Changing the active terminal profile does not redirect an existing harness connection.

| Agent          | Default user configuration                              | Bridge shape                                    |
| -------------- | ------------------------------------------------------- | ----------------------------------------------- |
| Claude Code    | `~/.claude.json`                                        | `mcpServers`, `type: stdio`, `command` + `args` |
| Codex          | `~/.codex/config.toml`                                  | `mcp_servers`, `command` + `args`               |
| Cursor         | `~/.cursor/mcp.json`                                    | `mcpServers`, `command` + `args`                |
| Windsurf       | `~/.codeium/windsurf/mcp_config.json`                   | `mcpServers`, `command` + `args`                |
| Gemini CLI     | `~/.gemini/settings.json`                               | `mcpServers`, `command` + `args`                |
| Copilot CLI    | `~/.copilot/mcp-config.json`                            | `mcpServers`, `type: local`, `command` + `args` |
| Custom harness | Descriptor-selected JSONC or TOML                       | Configurable server key and bridge shape        |
| OpenCode       | `~/.config/opencode/opencode.json` or existing `.jsonc` | `mcp`, `type: local`, `command` array           |

Claude honors `CLAUDE_CONFIG_DIR`; Codex honors `CODEX_HOME`; OpenCode honors
`OPENCODE_CONFIG` and `XDG_CONFIG_HOME`. Unrelated settings and comments are preserved.
Malformed, disabled, conflicting, or concurrently modified configurations are refused.
Project or managed harness settings may override these user-level files.

The CLI copies its executable to a stable location under the profile directory,
`<config-dir>/runtime/durin` (`durin.exe` on Windows). Agent configs contain that
absolute runtime path and profile references, never tokens, so upgrading or
removing the installed CLI does not break them. Rerunning `durin` migrates bridge
entries and hooks written by the earlier TypeScript CLI to the new runtime, keeping
comments and unrelated settings; until then they keep using its Node runtime.
Because agents execute that runtime, on macOS and Linux the CLI requires
the profile directory and its `runtime` directory to be owned by you with no group or
other permissions (for example 0700). It refuses a configured or resolved path that
passes through a symlink another user owns or a world-writable directory without the
sticky bit; intermediate links of a multi-hop symlink chain are not checked. An
installed runtime is reused only while its files match and no other user can modify
them. These checks do not run on Windows. As before, PEM certificates named by
`NODE_EXTRA_CA_CERTS` are trusted in addition to the system's roots; on Linux,
`SSL_CERT_FILE` and `SSL_CERT_DIR` also select the trusted certificates. All three
are passed to the verification child when present; custom enterprise certificate
settings must also be available to your harness.

## Direct MCP and credentials

`durin mcp endpoint --profile <id>` prints the resource URL. A direct HTTPS MCP
client authorizes that resource independently using discovered OAuth metadata and
PKCE. It does not inherit the CLI grant. Direct native tool calls supply Durin's
`_meta["io.durin/control"]` idempotency/approval metadata; see the
[wire example](#direct-tool-call-example). Clients that cannot
supply this metadata can use `durin mcp serve`.

The stdio bridge adds missing operation keys, keeps pending/uncertain calls across
process restarts, and resumes the same approval. It retains native schemas and
results. Its ledger stores hashes and operation IDs, not tool arguments. A result
that is not an error clears its pending record, including a structured-only result and
a created task, whose outcome arrives through `tasks/result`. An `input_required`
result keeps it, because the client answers by repeating the call. An approval is used
once: when the approved call returns a tool error, the bridge keeps its operation key
but not the approval. A call with no response or a protocol error keeps both. Records
expire 24 hours after their last change, after which an identical call is a new
operation, even while its approval is pending.

MCP credentials use macOS Keychain, Windows Credential Manager, or Linux Secret Service.
There is no plaintext fallback. Account-session tokens remain in memory only during
onboarding. `logout` affects the selected CLI-owned MCP grant, retains config/profile
metadata, and reports remote revocation separately. If the authorization server doesn't
confirm the revocation, the grant stays stored so that `durin logout` can retry. That
covers no HTTP answer (a connection, DNS, or TLS failure, or a timeout), a redirect or
any 4xx or 5xx answer from the revocation endpoint (captive portals and proxies send
these too), and metadata that is missing or unreadable. Only a 2xx answer counts as
revoked. `durin logout` marks the profile in `<config-dir>/revocations/` before it
contacts the server and removes the mark only after the local credentials are gone, so a
logout that is interrupted (for example with Ctrl-C) or fails partway still counts as
unfinished. Anything left at the mark's path counts, even a damaged file or a broken
symlink. If durin can't write the mark (for example, because the disk is full), logout
clears the grant locally rather than keep it without a block. Until sign-out finishes,
every MCP call through `durin mcp serve`, `durin tools …`, and `durin verify` is
refused, and the grant is neither used nor refreshed. A bridge that was already running
closes within about a second, ending its event stream; a bridge started while sign-out
is unfinished stays open so that each call explains why it is refused. The block lifts
when a retried `durin logout` succeeds, when `durin logout --force` clears the grant
locally (it works offline), or when you sign in to the profile again with `durin`.
Signing in again never reuses the kept grant: durin first retries revoking it, then
deletes it. If the authorization server still can't confirm the revocation, durin moves
the old grant's tokens to their own entry in the same OS credential store, keeps only a
private index (ids and timestamps, no tokens) in `<config-dir>/revocations/`, and
continues signing in. If the credential store can't take them, sign-in stops and the
profile stays blocked, with the old grant where it was. Later `durin mcp serve`, `durin
tools …`, `durin verify`, `durin logout`, and `durin` sign-ins for that profile retry
those revocations for up to 10 seconds without waiting for a busy profile, and forget
each old grant once it is revoked or the server says it offers no revocation. A failed
retry never stops the command. Sign-out finishes without revoking only when the server's
own metadata lists no revocation endpoint, or when it lists an unsafe one, or one on
another host, that durin will never call; then the grant is cleared locally. If the authorization server revokes
the grant itself, the next MCP call through a bridge or `durin tools …` is refused after
one refused refresh, the stored tokens are deleted rather than retried, and durin asks
you to sign in again with `durin`. Other clients' OAuth grants and browser sessions are
unaffected.

If a process dies while holding a profile lock, the CLI reports its exact lock path.
Stop Durin and the profile's bridges before removing that abandoned lock, then retry
with the same operation key. Locks are not stolen automatically.

## Direct tool call example

A direct MCP client supplies operation metadata with its tool request:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "sandbox__read_document",
    "arguments": { "resource": "engineering/handbook" },
    "_meta": {
      "io.durin/control": {
        "idempotencyKey": "handbook-read-1"
      }
    }
  }
}
```

For an independently approved retry, preserve the arguments and idempotency key
and add `approvalId` inside the same control object. Use the CLI's stdio bridge
when your client cannot supply this metadata.

## Development and verification

```sh
gofmt -l .   # must print nothing
go vet ./...
go test ./internal/... ./cmd/... ./tools/...
e2e/run.sh
go run ./tools/checksecrets
# Optional actual OS credential-store round trip with synthetic values and cleanup,
# in a session with an unlocked credential store:
DURIN_TEST_KEYRING=1 go test ./internal/credentials/
# Release packages for this OS/architecture in ignored release/ (needs npm,
# and dpkg-deb on Linux):
go run ./tools/release package
```

These check formatting, vet, CLI unit/integration tests, the black-box parity
harness, and repository credential patterns. CI also cross-compiles for Windows,
macOS, and Linux ARM64. `e2e/run.sh` runs a fresh build against local fake servers
with a private D-Bus session and unlocked keyring, and compares each scenario with
goldens recorded from the TypeScript CLI. It needs `dbus-daemon`,
`gnome-keyring-daemon`, and `secret-tool` (Debian/Ubuntu packages `dbus`,
`gnome-keyring`, and `libsecret-tools`). Tests use isolated local files and
synthetic credentials. The actual OS credential-store test is opt-in.
No Durin server, website, infrastructure, provider credentials, or account sessions
are stored in this repository. Local tests do not prove hosted provider readiness
or acceptance by every installed agent harness.

`internal/contracts` contains only the wire schemas this client consumes.
`internal/ports` defines the CLI's narrow interfaces as Go interfaces; adapters
remain in `internal/app`, and `cmd/durin` is the entry point. The CLI builds
independently, with no private repository or workspace dependency. Update client
contracts with compatibility tests for the server responses the CLI consumes.
[The Go port](docs/go-port.md) records what the rewrite from TypeScript kept and
changed, and how parity is checked.

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup,
verification, and pull requests, and [SECURITY.md](SECURITY.md) for confidential
vulnerability reports. The [state audit](docs/cli-state-audit.md) explains which
state belongs to the server, which local records are required, and the fixes from
the repository review.

## Credentials and publication

The CLI reports unexpected command failures and panics to Durin's Sentry CLI project using a public DSN embedded
in the executable. Reports include the CLI version, platform, error type, and
stack locations. Error messages are replaced with a fixed description; absolute
paths, credentials, command arguments, tool payloads, user details, and console
output are excluded. Expected usage and authorization errors are not reported.
Command execution is traced at 100%. Reporting is best effort, with a two-second
flush timeout after commands finish.
To disable reporting and traces, set `DO_NOT_TRACK=1` (or `true`) in
the environment that starts the CLI and your agent. For a single invocation:

```sh
DO_NOT_TRACK=1 durin verify --profile <profile-id>
```

In PowerShell, use `$env:DO_NOT_TRACK = '1'` before running `durin` or starting
your agent. Setup passes this choice to its verification subprocess. Reporting
is also disabled when `NODE_ENV=test`; local hook commands and the observer do not
initialize it, and telemetry never includes captured hook or traffic content.

Never commit local environment files, API keys, account sessions, client profiles,
private keys, or credential-store exports. These are not required to build or test.
The secret check reports file names and credential categories, never their values.
For a broader offline scan, run `trufflehog filesystem --no-verification --no-update .`
on a clean source checkout and review all findings before publishing.

## Publish to npm

npm publishing is manual. Publishing requires maintainer access to npm; building,
testing, and contributing do not. You need access to the `@accessdurin` npm scope,
either as its account owner or through the `accessdurin` npm organization. Browser
login does not authenticate your terminal; `npm whoami` checks the terminal's session.

Publish the npm packages from the GitHub release's assets, which the
[release workflow](docs/distribution.md#build-and-release) builds and starts on
each target OS. `@accessdurin/cli` is the launcher; its optional dependencies
name the five platform packages at the same version, so publish those first:

```sh
# In a directory holding the release's assets and SHA256SUMS:
sha256sum --ignore-missing --check SHA256SUMS
npm whoami --registry=https://registry.npmjs.org/
# If whoami fails, sign in and complete the browser prompt:
npm login --registry=https://registry.npmjs.org/
for platform in linux-x64 linux-arm64 darwin-x64 darwin-arm64 win32-x64; do
  npm publish --access public ./accessdurin-cli-$platform-1.1.0.tgz
done
npm publish --dry-run --access public ./accessdurin-cli-1.1.0.tgz
npm publish --access public ./accessdurin-cli-1.1.0.tgz
```

Complete npm's authentication/2FA prompt when requested. Each package's
`publishConfig` selects the public npm registry and public access; this does not
change the GitHub repository's visibility. A platform package
(`@accessdurin/cli-<os>-<arch>`) contains the executable, the MIT `LICENSE`, and
generated `THIRD_PARTY_LICENSES.md`. The launcher contains `bin/durin.js`,
`package.json`, this README, and the MIT `LICENSE`; it requires Node 18 or later
only to start the executable.

After publishing, check the registry and run the released executable:

```sh
npm view @accessdurin/cli version --registry=https://registry.npmjs.org/
npx @accessdurin/cli --help
```

For subsequent releases, update `Version` in `internal/version/version.go`,
release through the workflow, and publish again. npm will not accept another
release of the same name and version.

See npm's [scoped publishing guide](https://docs.npmjs.com/creating-and-publishing-scoped-public-packages/)
and [`npm publish` reference](https://docs.npmjs.com/cli/v11/commands/npm-publish/).

## License

Durin's code and documentation are MIT licensed. See [LICENSE](LICENSE). The
Claude plugin includes its own [copy](plugins/durin/LICENSE). Dependencies and
ported code retain their upstream licenses; see [license provenance and
distribution](licenses/README.md).
