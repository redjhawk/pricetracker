package renewal

import "testing"

// TC-011
func TestAllowedURL_TC011_OnlyLeboncoinOverHTTPS(t *testing.T) {
	for _, raw := range []string{"https://www.leboncoin.fr/x", "https://leboncoin.fr/", "https://www.leboncoin.fr:443/ad/1"} {
		if !AllowedURL(raw, "") {
			t.Errorf("AllowedURL(%q) = false, want true", raw)
		}
	}
}

func TestAllowedURL_TC011_RefusesOtherSitesLookAlikesAndSchemes(t *testing.T) {
	for _, raw := range []string{
		"https://other.example",
		"http://www.leboncoin.fr.evil.example",
		"https://leboncoin.fr.evil.example/",
		"https://evilleboncoin.fr/",
		"http://www.leboncoin.fr/",
		"https://user@www.leboncoin.fr/",
		"https://www.leboncoin.fr:8443/",
		"file:///etc/passwd",
		"javascript:1",
		"data:text/html,hello",
		"about:blank",
		"",
	} {
		if AllowedURL(raw, "") {
			t.Errorf("AllowedURL(%q) = true, want false", raw)
		}
	}
}

func TestAllowedURL_TC011_TestOriginIsAcceptedOnlyWhenGiven(t *testing.T) {
	if !AllowedURL("http://127.0.0.1:9/ad/1", "http://127.0.0.1:9") {
		t.Error("the test origin was refused")
	}
	if AllowedURL("http://127.0.0.1:9/ad/1", "") {
		t.Error("a local address was allowed without a test origin")
	}
}
