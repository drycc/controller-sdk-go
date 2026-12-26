# Controller Go SDK
[![Build Status](https://woodpecker.drycc.dev/api/badges/drycc/controller-sdk-go/status.svg)](https://woodpecker.drycc.dev/drycc/controller-sdk-go)
[![codecov](https://codecov.io/gh/drycc/controller-sdk-go/branch/main/graph/badge.svg)](https://codecov.io/gh/drycc/controller-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/drycc/controller-sdk-go)](https://goreportcard.com/report/github.com/drycc/controller-sdk-go)
[![codebeat badge](https://codebeat.co/badges/79dde330-50c5-45db-a1ef-cb6c48af5f5f)](https://codebeat.co/projects/github-com-drycc-controller-sdk-go-main)
[![GoDoc](https://godoc.org/github.com/drycc/controller-sdk-go?status.svg)](https://godoc.org/github.com/drycc/controller-sdk-go)

This is the Go SDK for interacting with the [Drycc Controller](https://github.com/drycc/controller).

### Usage

```go
import drycc "github.com/drycc/controller-sdk-go"
import "github.com/drycc/controller-sdk-go/apps"
```

Construct a drycc client to interact with the controller API. Then, get the first 100 apps the user has access to.

```go
//                    Verify SSL, Controller URL, API Token
client, err := drycc.New(true, "drycc.test.io", "abc123")
if err != nil {
    log.Fatal(err)
}
apps, _, err := apps.List(client, 100)
if err != nil {
    log.Fatal(err)
}

// Create app in a workspace (workspace is required in the new API)
app, err := apps.New(client, "example-go", "team-a")
if err != nil {
    log.Fatal(err)
}

_ = app
```

### Workspaces

```go
import drycc "github.com/drycc/controller-sdk-go"
import "github.com/drycc/controller-sdk-go/workspaces"
import members "github.com/drycc/controller-sdk-go/workspaces/members"
import invitations "github.com/drycc/controller-sdk-go/workspaces/invitations"
```

```go
client, err := drycc.New(true, "drycc.test.io", "abc123")
if err != nil {
    log.Fatal(err)
}

ws, err := workspaces.Create(client, "team-a", "team-a@example.com")
if err != nil {
    log.Fatal(err)
}

_, _, err = members.List(client, ws.ID, 100)
if err != nil {
    log.Fatal(err)
}

_, err = invitations.Create(client, ws.ID, "new-user@example.com")
if err != nil {
    log.Fatal(err)
}
```

### Authentication

Pass an existing raw Controller token directly to `drycc.New`; do not add an authorization scheme prefix. The SDK creates the request header from the token.

```go
client, err := drycc.New(true, "https://drycc.example.com", "abc123")
if err != nil {
    log.Fatal(err)
}
```

For interactive applications, `auth.Login` starts browser authentication and returns the `Location` URL, not a token. Open that URL in a browser and exchange its `key` with `auth.Token` after authorization. The following complete flow polls while authorization is pending:

```go
import (
    "errors"
    "fmt"
    "log"
    "net/url"
    "time"

    drycc "github.com/drycc/controller-sdk-go"
    "github.com/drycc/controller-sdk-go/auth"
)
```

```go
// Create a client with a blank token to start browser login.
client, err := drycc.New(true, "https://drycc.example.com", "")
if err != nil {
    log.Fatal(err)
}
location, err := auth.Login(client)
if err != nil {
    log.Fatal(err)
}
loginURL, err := url.Parse(location)
if err != nil {
    log.Fatal(err)
}
key := loginURL.Query().Get("key")
if key == "" {
    log.Fatal("browser login URL is missing its key")
}
fmt.Printf("Open %s in a browser and complete login.\n", location)

deadline := time.Now().Add(10 * time.Minute)
for {
    token, err := auth.Token(client, key, "example-sdk")
    if (err == nil || drycc.IsErrAPIMismatch(err)) && token.Token != "" && token.Token != "fail" {
        client.Token = token.Token
        break
    }
    if err != nil && !drycc.IsErrAPIMismatch(err) {
        var notFound drycc.ErrNotFound
        if !errors.As(err, &notFound) {
            log.Fatal(err)
        }
    }
    if !time.Now().Before(deadline) {
        log.Fatal("timed out waiting for browser login")
    }
    time.Sleep(5 * time.Second)
}
```

For a complete usage guide to the SDK, see [full package documentation](https://godoc.org/github.com/drycc/controller-sdk-go).

[v2.18]: https://github.com/drycc/workflow/releases/tag/v2.18.0
[k8s-home]: http://kubernetes.io
[install-k8s]: http://kubernetes.io/gettingstarted/
[mkdocs]: http://www.mkdocs.org/
[issues]: https://github.com/drycc/workflow/issues
[prs]: https://github.com/drycc/workflow/pulls
[Drycc website]: http://drycc.com/
[blog]: https://blog.drycc.info/blog/
[#community slack]: https://github.com/orgs/drycc/discussions
[slack community]: https://github.com/orgs/drycc/discussions
[v2.18]: https://github.com/drycc/workflow/releases/tag/v2.18.0
[v2.19]: https://web.drycc.com
[v2.19.0]: https://gist.github.com/Cryptophobia/24c204583b18b9fc74c629fb2b62dfa3/revisions
[v2.19.1]: https://github.com/drycc/workflow/releases/tag/v2.19.1
[v2.19.2]: https://github.com/drycc/workflow/releases/tag/v2.19.2
[v2.19.3]: https://github.com/drycc/workflow/releases/tag/v2.19.3
[v2.19.4]: https://github.com/drycc/workflow/releases/tag/v2.19.4
