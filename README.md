# san_remote (the browser bridge)

San Remote's browser bridge: the repository
[wargasipil/san_remote](https://github.com/wargasipil/san_remote) and the Go
module `github.com/wargasipil/san_remote`. It connects Go code, a CLI and
Claude (MCP) to your own Chrome or Edge, signed in as you, through a browser
extension. It carries tabs, JavaScript and screenshots (RemoteService), and
calls to Connect services that an extension's service worker serves (worker
services).

It knows no website (the user, 2026-12-04: "the responsebility of
packages/san_remote is bridge browser to cli or library so we can remote
browser, handling site like X, thread and other should not be there"). The
site services (X, Threads, Facebook, ...) are **San Remote Apps**, built on
this module in the san_knowledge repository:
[golang/apps/san_remote_apps](https://github.com/Vaziria/san_knowledge/tree/main/golang/apps/san_remote_apps).

```
your Go code ──Client (Connect)────────▶ hub (serve, :7476) ◀── extension ──▶ tab
your Go code ──worker service (Connect)─▶ hub (serve, :7476) ◀── extension's service worker
san_remote CLI / MCP ──RemoteService───▶ hub (serve, :7476)
a web page on loopback ──RemoteService over chrome.runtime ports──▶ extension ──▶ tab
```

- **The hub** (`hub/`, served on 127.0.0.1:7476): the extension attaches to
  it and runs the JavaScript and tab commands it sends. It also carries
  calls to **worker services**, Connect services the extension's service
  worker serves ([docs/worker-services.md](docs/worker-services.md)).
- **`page/`**: the toolkit a site service is built on, for whoever writes
  one (San Remote Apps does): a tab of its own, calls into the site's
  injected script, waits that retry when the page reloads, pace, the window
  brought to the front, a screenshot on failure.
- **`server/`**: the hub inside another program, as San Tower's Browser
  Remote Server (in san_knowledge) runs it.
- **The client SDK** (the root package, `san_remote`): `NewClient`,
  `Remote()`, worker-service helpers, typed errors, and `Call`/`Stream` for
  a program's own services on the same conventions.
- **`cli/`**: its own module, `github.com/wargasipil/san_remote/cli`: the
  `san_remote` command (`serve`, `browsers`, `tabs`, `exec`, `open`,
  `navigate`, `close`, `focus`, `screenshot`, `mcp`) as packages
  (`cli/commands`, `cli/mcp`) that other programs add their commands and
  MCP tools to, and the binary (`cli/cmd/san_remote`).
- **`protos/` and `gen/`**: the Connect API; `buf generate` here writes the
  Go code into `gen/` and the extension's TypeScript into
  `extension/src/gen/`. ExtensionService (`protos/san/remote/extension/v1`)
  is TypeScript only: `buf.gen.yaml` keeps it out of the Go plugins.
- **`extension/`**: the Chrome/Edge extension (TypeScript, Vite). Its own
  empty `go.mod` keeps Go tooling out of its `node_modules`.
- **`hubtest/`, `pagetest/`**: fake browsers and pages for tests
  (`hubtest.AttachWorker`: a fake browser serving worker services).
- **`e2e/`**: end-to-end tests against a real browser, skipped unless asked
  for.

How to install the extension and use the CLI and MCP server:
**[docs/readme.md](docs/readme.md)**.

## Use it from Go

Releases are git tags: `vX.Y.Z` for the root module and `cli/vX.Y.Z` for
the command line's module. The first ones are `v0.1.0` and `cli/v0.1.0`
(2026-12-04).

```
go get github.com/wargasipil/san_remote@latest                          # the client SDK, server, page, hub, ...
go get github.com/wargasipil/san_remote/cli@latest                      # cli/commands and cli/mcp, for your own command line
go install github.com/wargasipil/san_remote/cli/cmd/san_remote@latest   # the binary, into $(go env GOPATH)/bin
```

They need Go 1.26 or newer. An older `go` switches to a Go 1.26 toolchain
by itself (`GOTOOLCHAIN=auto`, the default), except outside a module when
`GO111MODULE=auto` is set: then it stops with `requires go >= 1.26.0
(running go 1.25.0)`. Run `go env -w GO111MODULE=on` (the default since Go
1.16), or install Go 1.26.

A binary from `go install` reports its module version
(`san_remote --version`: `v0.1.0`); one from `build.ps1` or `build.sh`
reports the build's date and time. The extension does not come with
`go install`: build it from a clone ([docs/readme.md](docs/readme.md#install)).

In san_knowledge this repository is the submodule
`golang/packages/san_remote`. The modules built on it point at it with a
`replace` for each module (`../../packages/san_remote` and
`../../packages/san_remote/cli`), so they build against the submodule's
files, not a release. In a fresh clone of san_knowledge, run
`git submodule update --init golang/packages/san_remote` first.

### The client SDK

Something must serve the hub: `san_remote serve`, or a program embedding
it (San Tower's Browser Remote Server), both at 127.0.0.1:7476.

```go
import (
	"errors"

	"github.com/wargasipil/san_remote"
	remotev1 "github.com/wargasipil/san_remote/gen/san/remote/v1"
)

sr := san_remote.NewClient("", san_remote.WithBrowser("Chrome")) // "": DefaultHubURL

res, err := sr.Remote().Exec(ctx, &remotev1.ExecRequest{Code: "return document.title"})
switch {
case errors.Is(err, san_remote.ErrUnavailable):
	// start san_remote serve; is the extension attached?
case errors.Is(err, san_remote.ErrRefused):
	log.Printf("refused: %s", san_remote.Reason(err))
case err != nil:
	return err
}
tabs, err := sr.Remote().ListTabs(ctx, nil) // a nil request is an empty one
```

- **`Remote()`** has one method per RemoteService RPC (`ListBrowsers`,
  `ListTabs`, `OpenTab`, `Navigate`, `CloseTab`, `FocusTab`, `Screenshot`,
  `Exec`), each taking the request message and returning the response
  message; `Raw()` is the generated Connect client.
- **`browser` is filled for you**: every request goes to `WithBrowser`'s
  browser (an id or a name, as `san_remote browsers` lists them), unless
  the request names one itself. Without it, the hub takes the only browser
  attached.
- **Timeouts**: `WithTimeout(d)` bounds every call. The default is none;
  the context still ends a call.
- **Errors** are `*san_remote.Error` (Code, Reason, Kind, Detail, Connect),
  and `errors.Is` matches the kind:

  | Error | Connect code | When |
  |---|---|---|
  | `ErrInvalid` | InvalidArgument | the service would refuse the request (checked before anything runs) |
  | `ErrRefused` | FailedPrecondition | refused for now: several browsers and none picked, or a service's own reason; `Reason(err)` says which |
  | `ErrNotThere` | NotFound | the browser, tab or thing asked for is not there |
  | `ErrRateLimited` | ResourceExhausted | the service limits the caller: wait |
  | `ErrUnavailable` | Unavailable | serve not running, no browser attached, the browser went away |
  | `ErrAborted` | Aborted | the page's script failed in the browser |
  | `ErrTimeout` | DeadlineExceeded | the browser or the call's timeout ran out |
  | `ErrUnimplemented` | Unimplemented | that server lacks the service or method |

  `connect.CodeOf(err)` and `errors.As(err, &*connect.Error)` still work.
  `WithErrorDetail(fn)` lets a program add finer kinds (`Error.Detail`):
  San Remote Apps adds its sites' refusals (not signed in, Shopee's
  cooldown).
- **Your own services on the same conventions**: build their generated
  client on `sr.HTTP()` and `sr.ConnectOptions()` (the browser interceptor
  comes along), and call them through `san_remote.Call(ctx, sr, fn, req)` or
  `san_remote.Stream(...)` (a `*ServerStream`: `for st.Receive() {
  st.Msg() }`, then `st.Err()` and `st.Close()`) for the timeout and the
  error mapping. That is how San Remote Apps' site client is made.
- `WithHTTPClient` and `WithConnectOptions` (your own interceptors,
  `connect.WithGRPC()`) set up every client.

### Embedding the hub

What San Tower does (through San Remote Apps' `server` package, which adds
the site services): run the hub in your own process, at the address the
extension, the CLI and Go clients expect.

```go
import "github.com/wargasipil/san_remote/server"

h := server.NewHub(log)
defer h.Close()
// No WriteTimeout: the extension's Attach stream stays open.
go (&http.Server{Addr: server.HubAddr, Handler: h.Handler(), ReadHeaderTimeout: 10 * time.Second}).ListenAndServe()

for _, b := range h.Browsers() {
	fmt.Println(b.GetName(), b.GetId())
}
```

`Handler` takes calls from this computer only; `LANHandler` from the local
network too (anyone there can then run code in the browsers). An app with
its own `http.ServeMux` can serve the hub next to its routes, under a
prefix; the extension's Server setting and Go clients then add the prefix
(`http://127.0.0.1:8080/san_remote`):

```go
appMux.Handle("/san_remote/", http.StripPrefix("/san_remote", h.Handler()))
```

`Guard` (loopback Host, only the extension attaches, no web page Origin)
covers that subtree only. A full server with it is in
[docs/worker-services.md](docs/worker-services.md#mount-san-remote-on-your-own-server).

### Worker services

A worker service is a Connect service the extension's service worker
serves; Go calls it at the hub with a generated connect-go client, and the
hub carries the call down the browser's Attach stream. The browser and tab
go along from the context as Connect headers (`San-Remote-Browser`,
`San-Remote-Tab`):

```go
client := thingv1connect.NewThingServiceClient(san_remote.HTTPClient(http.DefaultClient), san_remote.DefaultHubURL)
// or: client := san_remote.Worker("", thingv1connect.NewThingServiceClient)
ctx = san_remote.WithTarget(ctx, san_remote.Target{Browser: "Chrome", Tab: 123})
res, err := client.Exec(ctx, connect.NewRequest(&thingv1.ExecRequest{...}))
```

The worker announces its services when it attaches (`san_remote browsers`
lists them); the hub answers `unimplemented` at once for any other. Unary
and server-streaming methods; cancelling and deadlines reach the worker.
How to add one (proto, `buf generate`, the TypeScript, Reload), the errors,
limits, security and tests:
**[docs/worker-services.md](docs/worker-services.md)**.

### The command line in your own program

`cli/commands` is the `san_remote` command tree as a package: put
`commands.Flags()` and `commands.Commands(commands.Options{...})` in your
root command, add your own commands next to them, and give the `mcp`
command your tools with `Options.MCPTools` (a `cli/mcp.Tools`: definitions
made with `mcp.Tool`, instructions, and a `Call`). San Remote Apps'
`san_remote_apps` is built that way.

## From a web page, through the extension

The extension's service worker serves RemoteService itself too (`ListTabs`,
`OpenTab`, `Navigate`, `CloseTab`, `FocusTab`, `Screenshot`, `Exec`, and
`ListBrowsers` listing only that browser), over `chrome.runtime` ports with
`@wargasipil/connectrpc-service-worker`, to any page served on this
computer's loopback: http or https on `localhost`, `127.0.0.1` or `[::1]`,
any port. No `serve` is needed for that. The commands run the same code as
the hub's, and both kinds show in the extension's debug panel. A page calls
it with `createServiceWorkerTransport({ extensionId:
'kmlmiiljeiakjbilabmpdiegmoagkmkg' })` and a RemoteService client; see
[extension/README.md](extension/README.md#calling-from-a-website). Any page
served on this machine's loopback can then run code in the signed-in
browser.

## Development

```bash
git clone https://github.com/wargasipil/san_remote
cd san_remote
pwsh build.ps1                      # vet + test (package and cli/), then bin/san_remote.exe and bin/san_remote
bash build.sh                       # the same without PowerShell
go vet ./... && go test ./...       # the package (cli/ and the extension are their own modules, so not walked)
cd cli && go vet ./... && go test ./...
go generate                         # after an RPC is added to RemoteService: rewrites remote_gen.go (internal/gensdk)
buf generate                        # after a proto change: Go in gen/, TS in extension/src/gen/
cd extension && npm ci && npm run build   # the extension, into extension/dist (Load unpacked there)
```

A new worker service needs its proto (left out of `buf.gen.yaml`'s Go
exclude list, so both Go and TypeScript are generated), its TypeScript in
`extension/src/background/` registered in `services.ts`, and a rebuild and
Reload of the extension:
[docs/worker-services.md](docs/worker-services.md#add-a-worker-service-step-by-step).

**`go.work`.** The root's `go.work` uses both modules, so in a clone
`cli/` builds against the root's own files, not the release its `go.mod`
names. `GOWORK=off go test ./...` in `cli/` tests it against that release,
as `go install` builds it.

**Releasing.** The root first, because `cli/go.mod` names its version:
1. Tag the root and push the tag: `git tag vX.Y.Z`, then
   `git push origin vX.Y.Z`.
2. In `cli/`: `GOWORK=off go get github.com/wargasipil/san_remote@vX.Y.Z`,
   then `GOWORK=off go mod tidy` and `GOWORK=off go test ./...`. Commit,
   and push the commit.
3. Tag that commit `cli/vX.Y.Z` and push the tag.

**Working from san_knowledge.** There the folder is a submodule. Commit and
push a change here first, on `main`. Then commit the new submodule pointer
in san_knowledge, together with the change there that uses it (San Remote
Apps, the tower).

**History.** This repository starts with one import commit (`bc19521`, made in
the split of 2026-12-04). It is `golang/packages/san_remote` of
san_knowledge at
[24e50b7](https://github.com/Vaziria/san_knowledge/commit/24e50b7). The
package's history before that, when it still held the sites, stays in
san_knowledge. The design and the reasons for it are in
[docs/external_repo/san_remote.md](https://github.com/Vaziria/san_knowledge/blob/main/docs/external_repo/san_remote.md)
there.
