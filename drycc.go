// Package drycc offers a SDK for interacting with the Drycc controller API.
//
// This package works by creating a client, which contains session information,
// such as the controller url and user token. The client is then passed to api methods,
// which use it to make requests.
//
// # Basic Example
//
// This example creates a client and then lists the apps that the user has access to:
//
//	import (
//	    drycc "github.com/drycc/controller-sdk-go"
//	    "github.com/drycc/controller-sdk-go/apps"
//	)
//
//	//                      Verify SSL, Controller URL, API Token
//	client, err := drycc.New(true, "drycc.test.io", "abc123")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	apps, _, err := apps.List(client, 100)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// # Authentication
//
// Pass an existing raw Controller token directly to [New]; do not add an
// authorization scheme prefix. The SDK creates the request header from the token.
//
//	client, err := drycc.New(true, "https://drycc.example.com", "abc123")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// For interactive applications, `auth.Login` starts browser authentication and
// returns the Location URL, not a token. Open that URL in a browser and exchange
// its key with `auth.Token` after authorization. This complete flow polls while
// authorization is pending:
//
//	import (
//	    "errors"
//	    "fmt"
//	    "log"
//	    "net/url"
//	    "time"
//
//	    drycc "github.com/drycc/controller-sdk-go"
//	    "github.com/drycc/controller-sdk-go/auth"
//	)
//
//	// Create a client with a blank token to start browser login.
//	client, err := drycc.New(true, "https://drycc.example.com", "")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	location, err := auth.Login(client)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	loginURL, err := url.Parse(location)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	key := loginURL.Query().Get("key")
//	if key == "" {
//	    log.Fatal("browser login URL is missing its key")
//	}
//	fmt.Printf("Open %s in a browser and complete login.\n", location)
//
//	deadline := time.Now().Add(10 * time.Minute)
//	for {
//	    token, err := auth.Token(client, key, "example-sdk")
//	    if (err == nil || drycc.IsErrAPIMismatch(err)) && token.Token != "" && token.Token != "fail" {
//	        client.Token = token.Token
//	        break
//	    }
//	    if err != nil && !drycc.IsErrAPIMismatch(err) {
//	        var notFound drycc.ErrNotFound
//	        if !errors.As(err, &notFound) {
//	            log.Fatal(err)
//	        }
//	    }
//	    if !time.Now().Before(deadline) {
//	        log.Fatal("timed out waiting for browser login")
//	    }
//	    time.Sleep(5 * time.Second)
//	}
//
// # Learning More
//
// See the godoc for the SDK's subpackages to learn more about specific SDK actions.
package drycc

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Client oversees the interaction between the drycc and controller
type Client struct {
	// HTTPClient is the transport that is used to communicate with the API.
	HTTPClient *http.Client

	// VerifySSL determines whether or not to verify SSL connections.
	// This should be true unless you know the controller is using untrusted SSL keys.
	VerifySSL bool

	// ControllerURL is the URL used to communicate with the controller.
	ControllerURL *url.URL

	// UserAgent is the user agent used when making requests.
	UserAgent string

	// API Version used by the controller, set after a http request.
	ControllerAPIVersion string

	// Version of the drycc controller in use, set after a http request.
	ControllerVersion string

	// Token is used to authenticate the request against the API.
	Token string
}

// APIVersion is the api version compatible with the SDK.
//
// In general, using an SDK that is a minor version out of date with the target controller
// is probably safe, as the drycc controller api follows semantic versioning and is backward
// compatible. However, using a SDK that is newer or a major version different than the
// controller is unsafe.
//
// If the SDK detects an API version mismatch, it will return ErrAPIMismatch.
const APIVersion = "2.3"

var (
	// ErrAPIMismatch occurs when the sdk is using a different api version than the drycc.
	ErrAPIMismatch = errors.New("API Version Mismatch between server and drycc")

	// DefaultUserAgent is used as the default user agent when making requests.
	DefaultUserAgent = fmt.Sprintf("Drycc Go SDK V%s", APIVersion)
)

// IsErrAPIMismatch returns true if err is an ErrAPIMismatch, false otherwise
func IsErrAPIMismatch(err error) bool {
	return err == ErrAPIMismatch
}

// New creates a new client to communicate with the api.
// The controllerURL is the url of the controller component, by default drycc.<cluster url>.com.
// A controllerURL without a scheme defaults to https.
// verifySSL determines whether or not to verify SSL connections.
// This should be true unless you know the controller is using untrusted SSL keys.
func New(verifySSL bool, controllerURL string, token string) (*Client, error) {
	// preventing issues like missing schemes.
	if !strings.HasPrefix(controllerURL, "http://") && !strings.HasPrefix(controllerURL, "https://") {
		controllerURL = "https://" + controllerURL
	}
	u, err := url.Parse(controllerURL)
	if err != nil {
		return nil, err
	}

	return &Client{
		HTTPClient:    createHTTPClient(verifySSL),
		VerifySSL:     verifySSL,
		ControllerURL: u,
		Token:         token,
		UserAgent:     DefaultUserAgent,
	}, nil
}
