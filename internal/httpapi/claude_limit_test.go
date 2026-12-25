package httpapi

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Issue #288: the 1024-character Claude token limit applies to the trimmed value;
// the 8192-character LeBoncoin session limit applies to the input as pasted.

// token100 is a valid synthetic Claude token of exactly 100 characters (hint "3Ab3").
var token100 = "sk-ant-oat01-" + strings.Repeat("Ab3", 29)

const tokenTooLongMessage = "The Claude token is too long (maximum 1024 characters)."

// TC-001
func TestClaudeLimit_TC001_PaddedTokenIsAcceptedAndStoredTrimmed(t *testing.T) {
	if len(token100) != 100 {
		t.Fatalf("fixture length %d", len(token100))
	}
	for _, test := range []struct{ name, pad string }{
		{"2000 spaces", strings.Repeat(" ", 2000)},
		{"tabs", strings.Repeat("\t", 2000)},
		{"line breaks", strings.Repeat("\r\n", 1000)},
	} {
		t.Run(test.name, func(t *testing.T) {
			server, _ := newSettingsServer(t)
			fake := withSecretNet(t, 200)
			recorder := putSettings(t, server, settingsBody(tokenPart(test.pad+token100+test.pad)), "")
			if recorder.Code != http.StatusOK {
				t.Fatalf("status %d, want 200: %s", recorder.Code, recorder.Body.String())
			}
			if got := fake.verifications(); !reflect.DeepEqual(got, []string{token100}) {
				t.Fatalf("verification calls %q, want one with the trimmed token", got)
			}
			_, token := loadSettings(t, server, "")
			assertHint(t, "reloaded token", token, true, "3Ab3")
		})
	}
}

// TC-002
func TestClaudeLimit_TC002_TrimmedTokenOver1024IsTooLong(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	storeSecrets(t, database, 0, nil, text(secretT))
	_, beforeToken := storedSecrets(t, database, 0)
	value := strings.Repeat(" ", 5) + strings.Repeat("a", 1025) + strings.Repeat(" ", 5)
	assertError(t, putSettings(t, server, settingsBody(tokenPart(value)), ""), 400, "INVALID_CLAUDE_TOKEN", tokenTooLongMessage)
	assertStoredToken(t, database, 0, beforeToken)
	if got := fake.verifications(); len(got) != 0 {
		t.Fatalf("verification calls %q", got)
	}
}

// TC-002
func TestClaudeLimit_TC002_TokenOf1024IsAccepted(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	storeSecrets(t, database, 0, nil, text(secretT))
	boundary := strings.Repeat("a", 1024)
	_, token := saveSettingsOK(t, server, settingsBody(tokenPart(boundary)), "")
	assertHint(t, "saved token", token, true, "aaaa")
	if got := fake.verifications(); !reflect.DeepEqual(got, []string{boundary}) {
		t.Fatalf("verification calls %d, want one with the 1024-character token", len(got))
	}
}

// TC-003
func TestClaudeLimit_TC003_WhitespaceOnlyTokenOfAnyLengthIsUntouched(t *testing.T) {
	for _, test := range []struct{ name, value string }{
		{"5000 spaces", strings.Repeat(" ", 5000)},
		{"tabs and line breaks", strings.Repeat("\t\n\r\n", 1250)},
	} {
		t.Run(test.name, func(t *testing.T) {
			server, database := newSettingsServer(t)
			fake := withSecretNet(t, 200)
			storeSecrets(t, database, 0, text(secretS), text(secretT))
			beforeSession, beforeToken := storedSecrets(t, database, 0)
			loadedSession, loadedToken := loadSettings(t, server, "")
			assertUntouchedSave(t, server, database, settingsBody(tokenPart(test.value)), loadedSession, loadedToken, beforeSession, beforeToken)
			if got := fake.verifications(); len(got) != 0 {
				t.Fatalf("verification calls %q", got)
			}
		})
	}
}

// TC-003
func TestClaudeLimit_TC003_NoTokenSavedStaysUnsaved(t *testing.T) {
	server, database := newSettingsServer(t)
	fake := withSecretNet(t, 200)
	beforeSession, beforeToken := storedSecrets(t, database, 0)
	loadedSession, loadedToken := loadSettings(t, server, "")
	assertHint(t, "token", loadedToken, false, "")
	assertUntouchedSave(t, server, database, settingsBody(tokenPart(strings.Repeat(" ", 5000))), loadedSession, loadedToken, beforeSession, beforeToken)
	if got := fake.verifications(); len(got) != 0 {
		t.Fatalf("verification calls %q", got)
	}
}

// TC-004
func TestClaudeLimit_TC004_BlankSessionInputIsUntouched(t *testing.T) {
	server, database := newSettingsServer(t)
	withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	beforeSession, beforeToken := storedSecrets(t, database, 0)
	loadedSession, loadedToken := loadSettings(t, server, "")
	assertUntouchedSave(t, server, database, settingsBody(sessionPart(strings.Repeat(" ", 9000), beforeSession.Revision)), loadedSession, loadedToken, beforeSession, beforeToken)
}

// TC-004
func TestClaudeLimit_TC004_SessionLimitAppliesToTheInputAsPasted(t *testing.T) {
	server, database := newSettingsServer(t)
	withSecretNet(t, 200)
	storeSecrets(t, database, 0, text(secretS), text(secretT))
	beforeSession, _ := storedSecrets(t, database, 0)
	value := strings.Repeat(" ", 9000) + "datadome=" + secretN
	assertError(t, putSettings(t, server, settingsBody(sessionPart(value, beforeSession.Revision)), ""), 400, "INVALID_SESSION", "The pasted text is too long (maximum 8192 characters).")
	assertStoredSession(t, database, 0, beforeSession)
}
