package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	drycc "github.com/drycc/controller-sdk-go"
	"github.com/drycc/controller-sdk-go/api"
)

const keyFixture = "61a7907bf5b34659a14f96371fed2ebc"

type fakeHTTPServer struct {
	loginBodies chan []byte
}

func (f *fakeHTTPServer) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	res.Header().Add("DRYCC_API_VERSION", drycc.APIVersion)

	if req.URL.Path == "/v2/auth/login/" && req.Method == "POST" {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			fmt.Println(err)
			res.WriteHeader(http.StatusInternalServerError)
			res.Write(nil)
			return
		}
		f.loginBodies <- body
		res.Header().Add("Location", fmt.Sprintf("/v2/login/drycc/?key=%s/?alias=test", keyFixture))
		res.WriteHeader(http.StatusFound)
		res.Write(nil)
		return
	}

	if req.URL.Path == "/v2/auth/token/61a7907bf5b34659a14f96371fed2ebc/" && req.Method == "GET" {
		res.WriteHeader(http.StatusOK)
		res.Write([]byte(`{"username":"test","token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"}`))
		return
	}
	fmt.Printf("Unrecognized URL %s\n", req.URL)
	res.WriteHeader(http.StatusNotFound)
	res.Write(nil)
}

func TestLogin(t *testing.T) {
	t.Parallel()

	handler := fakeHTTPServer{loginBodies: make(chan []byte, 1)}
	server := httptest.NewServer(&handler)
	defer server.Close()

	drycc, err := drycc.New(false, server.URL, "abc")
	if err != nil {
		t.Fatal(err)
	}

	actual, err := Login(drycc)
	if err != nil {
		t.Fatal(err)
	}

	expected := fmt.Sprintf("/v2/login/drycc/?key=%s/?alias=test", keyFixture)
	if actual != expected {
		t.Errorf("Expected %s, Got %s", expected, actual)
	}

	body := <-handler.loginBodies
	if len(body) != 0 {
		t.Errorf("Expected empty login request body, Got %q", body)
	}
	if len(body) > 0 {
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("Expected login request body to contain valid JSON, Got %q: %v", body, err)
		} else {
			for _, key := range []string{"username", "password"} {
				if _, ok := payload[key]; ok {
					t.Errorf("Expected login request body not to contain %q, Got %q", key, body)
				}
			}
		}
	}
}

func TestToken(t *testing.T) {
	t.Parallel()

	handler := fakeHTTPServer{}
	server := httptest.NewServer(&handler)
	defer server.Close()

	drycc, err := drycc.New(false, server.URL, "abc")
	if err != nil {
		t.Fatal(err)
	}
	expected := api.AuthTokenResponse{
		Username: "test",
		Token:    "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
	}

	token, err := Token(drycc, keyFixture, "test")
	if err != nil {
		t.Error(err)
	}

	if token != expected {
		t.Errorf("Expected %s, Got %s", expected, token)
	}
}
