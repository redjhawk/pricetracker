package renewal

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode"
	"unicode/utf8"
)

// ErrInvalidInput reports input events that break the rules of the API contract.
var ErrInvalidInput = errors.New("the input events are not valid")

const (
	maxEvents     = 64
	maxDelta      = 2000
	maxTextLength = 256
)

// allowedKeys are the keys relayed to the page. Tab and Escape keep their meaning in the operator's browser.
var allowedKeys = map[string]bool{
	"Enter": true, "Backspace": true, "Delete": true, "ArrowLeft": true, "ArrowRight": true,
	"ArrowUp": true, "ArrowDown": true, "Home": true, "End": true, "PageUp": true, "PageDown": true,
}

// rawEvent keeps which fields an event carries, so absent and extra fields are told apart.
type rawEvent map[string]json.RawMessage

// ParseInput decodes and validates an input body against the viewport. Either every event is valid
// or ErrInvalidInput is returned.
func ParseInput(body []byte, viewport Viewport) ([]InputEvent, error) {
	var envelope struct {
		Events []rawEvent `json:"events"`
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&envelope); err != nil || decoder.More() {
		return nil, ErrInvalidInput
	}
	if len(envelope.Events) == 0 || len(envelope.Events) > maxEvents {
		return nil, ErrInvalidInput
	}
	events := make([]InputEvent, 0, len(envelope.Events))
	for _, raw := range envelope.Events {
		event, ok := parseEvent(raw, viewport)
		if !ok {
			return nil, ErrInvalidInput
		}
		events = append(events, event)
	}
	return events, nil
}

func parseEvent(raw rawEvent, viewport Viewport) (InputEvent, bool) {
	var event InputEvent
	if !field(raw, "type", &event.Type) {
		return event, false
	}
	switch event.Type {
	case "mouse":
		return event, parseMouse(raw, viewport, &event)
	case "key":
		return event, onlyFields(raw, "type", "key") && field(raw, "key", &event.Key) && allowedKeys[event.Key]
	case "text":
		return event, onlyFields(raw, "type", "text") && field(raw, "text", &event.Text) && validText(event.Text)
	}
	return event, false
}

func parseMouse(raw rawEvent, viewport Viewport, event *InputEvent) bool {
	if !field(raw, "action", &event.Action) || !field(raw, "x", &event.X) || !field(raw, "y", &event.Y) {
		return false
	}
	if event.X < 0 || event.X > viewport.Width || event.Y < 0 || event.Y > viewport.Height {
		return false
	}
	switch event.Action {
	case "down", "up", "move":
		return onlyFields(raw, "type", "action", "x", "y")
	case "wheel":
		return onlyFields(raw, "type", "action", "x", "y", "deltaX", "deltaY") &&
			field(raw, "deltaX", &event.DeltaX) && field(raw, "deltaY", &event.DeltaY) &&
			validDelta(event.DeltaX) && validDelta(event.DeltaY)
	}
	return false
}

// field decodes the required field name of raw into target.
func field(raw rawEvent, name string, target any) bool {
	value, ok := raw[name]
	return ok && json.Unmarshal(value, target) == nil
}

// onlyFields reports whether raw has no field other than names.
func onlyFields(raw rawEvent, names ...string) bool {
	allowed := map[string]bool{}
	for _, name := range names {
		allowed[name] = true
	}
	for name := range raw {
		if !allowed[name] {
			return false
		}
	}
	return true
}

func validDelta(delta int) bool { return delta >= -maxDelta && delta <= maxDelta }

func validText(text string) bool {
	if !utf8.ValidString(text) {
		return false
	}
	count := utf8.RuneCountInString(text)
	if count == 0 || count > maxTextLength {
		return false
	}
	for _, r := range text {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
