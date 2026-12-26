package httpapi

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Issue #289: the LeBoncoin limit (8192) applies to the input as pasted; the
// Claude token limit (1024) applies after surrounding whitespace is trimmed.

const claudeTooLong = "The Claude token is too long (maximum 1024 characters)."

// TC-001
func TestLimitWording_TC001_PaddedSessionOverRawLimitIsRefused(t *testing.T) {
	server, database := newSettingsServer(t)
	withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	loadedSession, _ := loadSettings(t, server, "")
	revision := int64(loadedSession["revision"].(float64))
	padding := strings.Repeat(" ", 4100)
	body := settingsBody(sessionPart(padding+"datadome="+secretN+padding, revision))
	assertError(t, putSettings(t, server, body, ""), 400, "INVALID_SESSION", "The pasted text is too long (maximum 8192 characters).")
	if session, _ := loadSettings(t, server, ""); !reflect.DeepEqual(session, loadedSession) {
		t.Fatalf("session after refusal %v, want unchanged %v", session, loadedSession)
	}
}

// TC-001 corner: the same value without the padding is accepted.
func TestLimitWording_TC001_SameValueWithoutPaddingIsAccepted(t *testing.T) {
	server, database := newSettingsServer(t)
	withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	loadedSession, _ := loadSettings(t, server, "")
	revision := int64(loadedSession["revision"].(float64))
	session, _ := saveSettingsOK(t, server, settingsBody(sessionPart("datadome="+secretN, revision)), "")
	assertHint(t, "saved session", session, true, "n0p1")
}

// TC-002
func TestLimitWording_TC002_PaddedShortTokenIsVerifiedTrimmed(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	recorder := putSettings(t, server, settingsBody(tokenPart(blankC2000+secretU)), "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("save: status %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	if got := fake.verifications(); !reflect.DeepEqual(got, []string{secretU}) {
		t.Fatalf("verification calls %q, want one with the trimmed token", got)
	}
	_, token := loadSettings(t, server, "")
	assertHint(t, "saved token", token, true, "uvst")
}

// TC-002 corner: a rejected padded token gives the verification error, not "too long".
func TestLimitWording_TC002_RejectedPaddedTokenGivesVerificationError(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 401)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	_, loadedToken := loadSettings(t, server, "")
	assertError(t, putSettings(t, server, settingsBody(tokenPart(blankC2000+secretU)), ""), 422, "CLAUDE_TOKEN_REJECTED", "")
	if got := fake.verifications(); !reflect.DeepEqual(got, []string{secretU}) {
		t.Fatalf("verification calls %q, want one with the trimmed token", got)
	}
	if _, token := loadSettings(t, server, ""); !reflect.DeepEqual(token, loadedToken) {
		t.Fatalf("token after rejection %v, want unchanged %v", token, loadedToken)
	}
}

// TC-003
func TestLimitWording_TC003_TrimmedTokenOver1024IsRefused(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	_, loadedToken := loadSettings(t, server, "")
	body := settingsBody(tokenPart(strings.Repeat(" ", 10) + strings.Repeat("u", 1025)))
	assertError(t, putSettings(t, server, body, ""), 400, "INVALID_CLAUDE_TOKEN", claudeTooLong)
	if got := fake.verifications(); len(got) != 0 {
		t.Fatalf("verification calls %q, want none", got)
	}
	if _, token := loadSettings(t, server, ""); !reflect.DeepEqual(token, loadedToken) {
		t.Fatalf("token after refusal %v, want unchanged %v", token, loadedToken)
	}
}

// TC-003 corner: 2000 spaces followed by a 1024-character token is not too long.
func TestLimitWording_TC003_PaddedTokenAtLimitIsVerified(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	atLimit := strings.Repeat("u", 1024)
	recorder := putSettings(t, server, settingsBody(tokenPart(blankC2000+atLimit)), "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("save: status %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	if got := fake.verifications(); len(got) != 1 || got[0] != atLimit {
		t.Fatalf("got %d verification calls, want one with the 1024-character token", len(got))
	}
}

// TC-004
func TestLimitWording_TC004_WhitespaceOnlyInputsOfAnyLengthStayUntouched(t *testing.T) {
	for _, test := range []struct{ name, session, token string }{
		{"spaces", blankW9000, blankC2000},
		{"tabs and line breaks", longBlank(9000), longBlank(2000)},
	} {
		t.Run(test.name, func(t *testing.T) {
			server, database := newSettingsServer(t)
			fake := withSecretNet(t, 200)
			storeSecrets(t, database, 0, text(secretS), text(secretT))
			loadedSession, loadedToken := loadSettings(t, server, "")
			storedSession, storedToken := storedSecrets(t, database, 0)
			revision := int64(loadedSession["revision"].(float64))
			body := settingsBody(sessionPart(test.session, revision), tokenPart(test.token))
			assertUntouchedSave(t, server, database, body, loadedSession, loadedToken, storedSession, storedToken)
			if got := fake.verifications(); len(got) != 0 {
				t.Fatalf("verification calls %q, want none", got)
			}
		})
	}
}
