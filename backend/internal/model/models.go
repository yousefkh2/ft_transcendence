package model

import "encoding/json"

type ClientMessage struct {
	Type      string `json:"type"`
	RoomCode  string `json:"roomCode,omitempty"`
	ObjectID  string `json:"objectId,omitempty"`
	Relation  string `json:"relation,omitempty"`
	TargetID  string `json:"targetId,omitempty"`
	X         int    `json:"x,omitempty"`
	Y         int    `json:"y,omitempty"`
	Text      string `json:"text,omitempty"`
	IsFinal   bool   `json:"isFinal,omitempty"`
	Token     string `json:"token,omitempty"`
	SDP       string `json:"sdp,omitempty"`
	Candidate string `json:"candidate,omitempty"`
	Role      string `json:"role,omitempty"`
	Ready     bool   `json:"ready"`
	// TargetUser is the user a voice signal (offer/answer/ICE candidate) is meant for.
	TargetUser string `json:"targetUser,omitempty"`
	// Connected reports in voice.status whether the microphone is live and connected to the other player.
	Connected bool `json:"connected"`
	// Payload carries game data relayed between the two players (game.layout, game.check_result).
	Payload json.RawMessage `json:"payload,omitempty"`
}

type ServerMessage struct {
	Type                string              `json:"type"`
	RoomCode            string              `json:"roomCode,omitempty"`
	Players             []LobbyPlayer       `json:"players,omitempty"`
	PlayerID            string              `json:"playerId,omitempty"`
	Role                string              `json:"role,omitempty"`
	CompletedObjectives []string            `json:"completedObjectives,omitempty"`
	Message             string              `json:"message"`
	ObjectPositions     map[string]Position `json:"objectPositions,omitempty"`
	RemainingSeconds    int                 `json:"remainingSeconds,omitempty"`
	Text                string              `json:"text,omitempty"`
	IsFinal             bool                `json:"isFinal,omitempty"`
	SDP                 string              `json:"sdp,omitempty"`
	Candidate           string              `json:"candidate,omitempty"`
	FromRole            string              `json:"fromRole,omitempty"`
	Countdown           int                 `json:"countdown"`
	Payload             json.RawMessage     `json:"payload,omitempty"`
	// FromUser is the user a relayed voice signal came from.
	FromUser string `json:"fromUser,omitempty"`
	// Peers lists the users already in the voice chat (voice.joined).
	Peers []string `json:"peers,omitempty"`
	// FailedChecks is the round's wrong checks so far (room.joined), so a rejoining client can show the checks left.
	FailedChecks int `json:"failedChecks,omitempty"`
	// Paused is true while the round clock stands still because a player lost the connection
	// (player.reconnecting, player.reconnected, room.joined).
	Paused bool `json:"paused,omitempty"`
	// ReconnectSeconds is how long the room still waits for the dropped player.
	ReconnectSeconds int `json:"reconnectSeconds,omitempty"`
	// VoiceRequired tells the lobby (lobby.updated) whether readying up needs a connected microphone.
	VoiceRequired *bool `json:"voiceRequired,omitempty"`
}

type LobbyPlayer struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Ready    bool   `json:"ready"`
	// VoiceConnected is true while the player's microphone is connected to the voice chat.
	VoiceConnected bool `json:"voiceConnected"`
}

type Objective struct {
	ID       string
	ObjectID string
	Relation string
	TargetID string
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}
