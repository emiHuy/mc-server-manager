package minecraft

import (
	"regexp"
	"strings"
	"time"
)

// EventType identifies the type of server event.
type EventType int

// Event describes something that happened on the server.
//
// Which fields are set depends on Type.
type Event struct {
	Type      EventType
	Timestamp time.Time
	Player    string // only meaningful for EventPlayerJoined, EventPlayerLeft, EventPlayerChat
	Message   string // the console message; for chat events, just the chat text
	State     State  // only meaningful for EventStateChanged
	Backup    string // backup ID; only meaningful for the backup events
}

// EventStateChanged is published by Instance when its state changes.
// The other events are parsed from console lines.
const (
	EventUnknown EventType = iota
	EventServerWarning
	EventServerError
	EventServerReady
	EventStateChanged
	EventPlayerJoined
	EventPlayerLeft
	EventPlayerChat
	EventBackupStarted
	EventBackupCompleted
	EventBackupFailed
)

var (
	logPatterns = []*regexp.Regexp{
		regexp.MustCompile(`^\[[^\]]+\]\s+\[([^\]]+)\]:\s*(.*)$`),
		regexp.MustCompile(`^\[([^\]]+)\]:\s*(.*)$`),
	}

	chatRegex  = regexp.MustCompile(`^<([^>]+)> (.+)$`)
	joinRegex  = regexp.MustCompile(`^([^[]+)\[[^]]+\] logged in with entity id \d+ at \(.*\)$`)
	leaveRegex = regexp.MustCompile(`^([^ ]+) lost connection: .+$`)
)

func (et EventType) String() string {
	switch et {
	case EventServerWarning:
		return "server_warning"
	case EventServerError:
		return "server_error"
	case EventServerReady:
		return "server_ready"
	case EventStateChanged:
		return "state_changed"
	case EventPlayerJoined:
		return "player_joined"
	case EventPlayerLeft:
		return "player_left"
	case EventPlayerChat:
		return "player_chat"
	case EventBackupStarted:
		return "backup_started"
	case EventBackupCompleted:
		return "backup_completed"
	case EventBackupFailed:
		return "backup_failed"
	default:
		return "unknown"
	}
}

func (et EventType) MarshalText() ([]byte, error) {
	return []byte(et.String()), nil
}

func (et *EventType) UnmarshalText(text []byte) error {
	for e := EventServerWarning; e <= EventBackupFailed; e++ {
		if e.String() == string(text) {
			*et = e
			return nil
		}
	}

	*et = EventUnknown
	return nil
}

// parseEvent turns a console line into an event. It returns false for lines that are not events.
func parseEvent(line string) (Event, bool) {
	level, message, ok := parseLine(line)
	if !ok {
		return Event{}, false
	}

	timestamp := time.Now()

	if level == "WARN" {
		return Event{Type: EventServerWarning, Timestamp: timestamp, Message: message}, true
	} else if level == "ERROR" {
		return Event{Type: EventServerError, Timestamp: timestamp, Message: message}, true
	} else if serverReady(level, message) {
		return Event{Type: EventServerReady, Timestamp: timestamp, Message: message}, true
	} else if player, chat, ok := playerChat(level, message); ok {
		return Event{Type: EventPlayerChat, Timestamp: timestamp, Player: player, Message: chat}, true
	} else if player, ok := playerJoined(level, message); ok {
		return Event{Type: EventPlayerJoined, Timestamp: timestamp, Player: player, Message: player + " joined the game"}, true
	} else if player, ok := playerLeft(level, message); ok {
		return Event{Type: EventPlayerLeft, Timestamp: timestamp, Player: player, Message: player + " left the game"}, true
	}
	return Event{}, false
}

func parseLine(line string) (level, message string, ok bool) {
	header, message, ok := parseHeaderAndMessage(line)
	if !ok {
		return "", "", false
	}

	switch {
	case strings.Contains(header, "INFO"):
		level = "INFO"
	case strings.Contains(header, "WARN"):
		level = "WARN"
	case strings.Contains(header, "ERROR"):
		level = "ERROR"
	default:
		return "", "", false
	}

	return level, message, true
}

func parseHeaderAndMessage(line string) (header, message string, ok bool) {
	for _, re := range logPatterns {
		if m := re.FindStringSubmatch(line); m != nil {
			return m[1], m[2], true
		}
	}
	return "", "", false
}

func serverReady(level, message string) bool {
	return level == "INFO" && strings.HasPrefix(message, "Done (") && strings.HasSuffix(message, `! For help, type "help"`)
}

func playerJoined(level, message string) (string, bool) {
	if level != "INFO" {
		return "", false
	}

	matches := joinRegex.FindStringSubmatch(message)
	if len(matches) != 2 {
		return "", false
	}

	return matches[1], true
}

func playerLeft(level, message string) (string, bool) {
	if level != "INFO" {
		return "", false
	}

	matches := leaveRegex.FindStringSubmatch(message)
	if len(matches) != 2 {
		return "", false
	}

	return matches[1], true
}

func playerChat(level, message string) (string, string, bool) {
	if level != "INFO" {
		return "", "", false
	}

	matches := chatRegex.FindStringSubmatch(message)
	if len(matches) != 3 {
		return "", "", false
	}
	player := matches[1]
	chat := matches[2]

	return player, chat, true
}
