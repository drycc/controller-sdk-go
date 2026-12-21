package drycc

import "testing"

func TestNewDefaultsSchemeToHTTPS(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		controllerURL string
		expected      string
	}{
		{name: "scheme-less", controllerURL: "drycc.example.com", expected: "https://drycc.example.com"},
		{name: "explicit http", controllerURL: "http://drycc.example.com", expected: "http://drycc.example.com"},
		{name: "explicit https", controllerURL: "https://drycc.example.com", expected: "https://drycc.example.com"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			client, err := New(true, test.controllerURL, "")
			if err != nil {
				t.Fatal(err)
			}
			if got := client.ControllerURL.String(); got != test.expected {
				t.Errorf("Expected %s, Got %s", test.expected, got)
			}
		})
	}
}
