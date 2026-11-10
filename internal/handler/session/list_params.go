package session

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

// applySessionListParams reads the optional list filters. Each one is off when
// its parameter is absent, so existing callers keep the same results.
func applySessionListParams(q *types.SessionListQuery, params url.Values) error {
	q.AssistantID = strings.TrimSpace(params.Get("assistant_id"))

	if raw := strings.TrimSpace(params.Get("has_messages")); raw != "" {
		hasMessages, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid has_messages: %q", raw)
		}
		q.HasMessages = hasMessages
	}

	from, err := parseSessionListTime("active_from", params.Get("active_from"))
	if err != nil {
		return err
	}
	to, err := parseSessionListTime("active_to", params.Get("active_to"))
	if err != nil {
		return err
	}
	if from != nil && to != nil && from.After(*to) {
		return fmt.Errorf("active_from must not be after active_to")
	}
	q.ActiveFrom, q.ActiveTo = from, to
	return nil
}

func parseSessionListTime(name, raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, fmt.Errorf("invalid %s: expected RFC3339", name)
	}
	return &parsed, nil
}
