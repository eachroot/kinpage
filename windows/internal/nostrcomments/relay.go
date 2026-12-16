package nostrcomments

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gorilla/websocket"
)

// Fetch loads the relay's recent history for these articles. The calling plugin
// retains earlier events and review decisions when it merges the result.
func Fetch(ctx context.Context, relay string, topics []string) ([]Event, error) {
	if len(topics) == 0 {
		return nil, nil
	}
	if _, err := publicURL(relay, "wss"); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	dialer := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	conn, response, err := dialer.DialContext(ctx, relay, nil)
	if err != nil {
		if response != nil {
			_ = response.Body.Close()
		}
		return nil, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	conn.SetReadLimit(60000)
	deadline, _ := ctx.Deadline()
	_ = conn.SetWriteDeadline(deadline)
	_ = conn.SetReadDeadline(deadline)

	var events []Event
	// Bound each filter. Typical sites use a single request.
	for offset := 0; offset < len(topics) && len(events) < MaxRecords; offset += 64 {
		batch := topics[offset:min(offset+64, len(topics))]
		wanted := make(map[string]bool, len(batch))
		for _, topic := range batch {
			wanted[topic] = true
		}
		filter := map[string]any{"kinds": []int{Kind}, "#I": batch, "limit": 200}
		if err := conn.WriteJSON([]any{"REQ", "kintalk-comments", filter}); err != nil {
			return nil, err
		}
		page, err := readPage(conn, wanted)
		if err != nil {
			return nil, err
		}
		events = append(events, page...)
	}
	_ = conn.WriteJSON([]any{"CLOSE", "kintalk-comments"})
	return events[:min(len(events), MaxRecords)], nil
}

func readPage(conn *websocket.Conn, wanted map[string]bool) ([]Event, error) {
	events := []Event{}
	for {
		var frame []json.RawMessage
		if err := conn.ReadJSON(&frame); err != nil {
			return nil, err
		}
		if len(frame) < 2 || string(frame[1]) != `"kintalk-comments"` {
			continue
		}
		switch string(frame[0]) {
		case `"EOSE"`:
			return events, nil
		case `"CLOSED"`:
			return nil, errors.New("中继拒绝评论查询")
		case `"EVENT"`:
			if len(frame) != 3 || len(events) >= 200 {
				continue
			}
			var event Event
			if json.Unmarshal(frame[2], &event) == nil {
				topic := event.Tag("I")
				if wanted[topic] && event.InThread(topic) && event.ValidSignature() {
					events = append(events, event)
				}
			}
		}
	}
}
