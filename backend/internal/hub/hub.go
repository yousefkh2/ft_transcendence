package hub

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"transcendence/backend/internal/auth"
	"transcendence/backend/internal/db"
	"transcendence/backend/internal/game"
	"transcendence/backend/internal/model"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type RoleResolver interface {
	GetParticipantRole(ctx context.Context, code, userID string) (sessionID, role string, err error)
}

type pooledRoleResolver struct {
	pool *pgxpool.Pool
}

func (r *pooledRoleResolver) GetParticipantRole(ctx context.Context, code, userID string) (string, string, error) {
	return db.GetParticipantRole(ctx, r.pool, code, userID)
}

type Player struct {
	id      string
	userID  string // set once the player joined a room
	conn    *websocket.Conn
	writeMu sync.Mutex
}

type Room struct {
	code                string
	players             map[string]*Player
	completedObjectives map[string]bool
	objectPositions     map[string]model.Position
	roundDeadline       time.Time
	startedAt           time.Time
	failedChecks        int
	finished            bool        // result already saved to the match history
	endTimer            *time.Timer // saves a lost round when time runs out
	// leaveTimers holds the roles whose player dropped and may still come back (see leaveRoom).
	leaveTimers map[string]*time.Timer
	// away lists who dropped from which role and until when they may come back (same keys as
	// leaveTimers). It lets the lobby offer a way back into the round (RejoinableMatch).
	away map[string]awaySeat
	// While a player is away the round clock stands still: pausedAt is when it stopped (zero while
	// it runs) and pausedLeft the round time that was left then. See pauseRoundLocked.
	pausedAt   time.Time
	pausedLeft time.Duration
}

// awaySeat is a role whose player dropped and may still come back.
type awaySeat struct {
	userID string
	until  time.Time
}

// roundGracePeriod gives the clients a little extra time: their own timer starts slightly
// before the server's, and a check sent in the last second should still count.
const roundGracePeriod = 5 * time.Second

// DefaultReconnectGrace is how long a dropped player's role is kept for them before the partner is
// told they left. pingInterval is how often connections are checked, so a dead one (Wi-Fi gone,
// laptop closed) is noticed within about pingInterval + pingTimeout instead of never.
const (
	DefaultReconnectGrace = 30 * time.Second
	pingInterval          = 15 * time.Second
	pingTimeout           = 10 * time.Second
)

type LobbyWatcher struct {
	id      string
	conn    *websocket.Conn
	writeMu sync.Mutex
}

// Hub  = owner of all live rooms.
type Hub struct {
	mu             sync.Mutex
	rooms          map[string]*Room
	allowedOrigins []string
	db             *pgxpool.Pool
	roles          RoleResolver
	lobbyWatchers  map[string]map[string]*LobbyWatcher
	lobbyReady     map[string]map[string]bool
	// lobbyStarting: the 5-second countdown is running.
	lobbyStarting map[string]bool
	// lobbyStarted: lobby.started was sent and the players are switching to the game. Leaving the
	// lobby socket is then part of the switch, so it must not remove the player from the lobby.
	// Removed when the round is saved or abandoned.
	lobbyStarted map[string]bool
	// gameJoinTimeout: how long both players have after lobby.started to join the game room.
	gameJoinTimeout time.Duration
	// Voice chat per lobby: code -> userID -> connection, and who has a working microphone.
	voicePeers     map[string]map[string]*Player
	voiceConnected map[string]map[string]bool
	// Live transcript per lobby code (transcript.go).
	transcripts map[string]*roundTranscript
	// voiceRequired blocks readying up until the player's microphone is connected.
	voiceRequired bool
	// isLobbyMember checks that a user joined the lobby through the API.
	isLobbyMember func(ctx context.Context, code, userID string) (bool, error)
	// Friends chat: userID -> that user's open chat connections (one per browser tab).
	chatMu      sync.Mutex
	chatClients map[string]map[*Player]struct{}
	// SaveMatch stores a finished round in the match history. Tests replace it; nil saves nothing.
	SaveMatch func(code string, startedAt, endedAt time.Time, endReason string, failedChecks int) error
	// AbandonMatch deletes a lobby whose round never began. Tests replace it; nil does nothing.
	AbandonMatch func(code string) error
	// ReconnectGrace: see DefaultReconnectGrace. Tests shorten it.
	ReconnectGrace time.Duration
}

// defaultGameJoinTimeout is long enough for a slow computer to load the game scene.
const defaultGameJoinTimeout = 30 * time.Second

func NewHub(pool *pgxpool.Pool) *Hub {
	return &Hub{
		rooms:           make(map[string]*Room),
		allowedOrigins:  []string{"localhost:5173"},
		db:              pool,
		roles:           &pooledRoleResolver{pool: pool},
		lobbyWatchers:   make(map[string]map[string]*LobbyWatcher),
		lobbyReady:      make(map[string]map[string]bool),
		lobbyStarting:   make(map[string]bool),
		lobbyStarted:    make(map[string]bool),
		gameJoinTimeout: defaultGameJoinTimeout,
		voicePeers:      make(map[string]map[string]*Player),
		voiceConnected:  make(map[string]map[string]bool),
		chatClients:     make(map[string]map[*Player]struct{}),
		// Set VOICE_REQUIRED=false to test without microphones (e.g. from the Godot editor).
		voiceRequired: strings.TrimSpace(os.Getenv("VOICE_REQUIRED")) != "false",
		isLobbyMember: func(ctx context.Context, code, userID string) (bool, error) {
			players, err := db.ListLobbyPlayers(ctx, pool, code)
			if err != nil {
				return false, err
			}
			for _, player := range players {
				if player.UserID == userID {
					return true, nil
				}
			}
			return false, nil
		},
		SaveMatch: func(code string, startedAt, endedAt time.Time, endReason string, failedChecks int) error {
			return db.FinishMatch(context.Background(), pool, code, startedAt, endedAt, endReason, failedChecks)
		},
		AbandonMatch: func(code string) error {
			return db.AbandonLobby(context.Background(), pool, code)
		},
		ReconnectGrace: DefaultReconnectGrace,
	}
}

func NewHubWithOrigins(origins []string, roles RoleResolver) *Hub {
	return &Hub{
		rooms:           make(map[string]*Room),
		allowedOrigins:  origins,
		roles:           roles,
		lobbyWatchers:   make(map[string]map[string]*LobbyWatcher),
		lobbyReady:      make(map[string]map[string]bool),
		lobbyStarting:   make(map[string]bool),
		lobbyStarted:    make(map[string]bool),
		gameJoinTimeout: defaultGameJoinTimeout,
		voicePeers:      make(map[string]map[string]*Player),
		voiceConnected:  make(map[string]map[string]bool),
		chatClients:     make(map[string]map[*Player]struct{}),
		voiceRequired:   true,
		ReconnectGrace:  DefaultReconnectGrace,
		isLobbyMember: func(ctx context.Context, code, userID string) (bool, error) {
			_, _, err := roles.GetParticipantRole(ctx, code, userID)
			if errors.Is(err, db.ErrNotInLobby) {
				return false, nil
			}
			return err == nil, err
		},
	}
}

func (h *Hub) HandleWebSocket(c echo.Context) error {
	return h.handleWebSocket(c, false)
}

func (h *Hub) HandleLobbyWebSocket(c echo.Context) error {
	return h.handleWebSocket(c, true)
}

func (h *Hub) handleWebSocket(c echo.Context, lobbyOnly bool) error {
	conn, err := websocket.Accept(c.Response().Writer, c.Request(), &websocket.AcceptOptions{OriginPatterns: h.allowedOrigins})
	if err != nil {
		log.Printf("websocket upgrade failed: %v", err)
		return nil
	}
	defer conn.CloseNow()

	playerID, err := newPlayerID()
	if err != nil {
		log.Printf("player ID generation failed: %v", err)
		return nil
	}

	player := &Player{
		id:   playerID,
		conn: conn,
	}

	log.Printf("websocket client connected: %s", playerID)

	ctx := context.Background()

	pingCtx, stopPing := context.WithCancel(ctx)
	defer stopPing()
	go keepAlive(pingCtx, conn)

	joinedRoom := ""
	joinedRole := ""
	subscribedLobby := ""
	subscribedUserID := ""

	defer func() {
		h.leaveRoom(joinedRoom, joinedRole, playerID)
		h.leaveLobby(subscribedLobby, subscribedUserID, playerID)
	}()

	for {
		var message model.ClientMessage

		if err := wsjson.Read(ctx, conn, &message); err != nil {
			log.Printf("websocket client disconnected: %s", playerID)
			return nil
		}

		switch message.Type {
		case "lobby.subscribe":
			if !lobbyOnly {
				_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "unknown message type"})
				continue
			}
			h.handleLobbySubscribe(ctx, conn, message, playerID, &subscribedLobby, &subscribedUserID)
		case "lobby.role":
			if !lobbyOnly {
				_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "unknown message type"})
				continue
			}
			h.handleLobbyRole(ctx, conn, message, subscribedLobby)
		case "lobby.ready":
			if !lobbyOnly {
				_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "unknown message type"})
				continue
			}
			h.handleLobbyReady(ctx, conn, message, subscribedLobby, subscribedUserID)
		case "room.join":
			h.handleRoomJoin(ctx, conn, player, message, &joinedRoom, &joinedRole)
		case "game.object_moved":
			h.handleObjectMoved(ctx, player, message, joinedRoom, joinedRole)
		case "voice.transcript":
			h.handleVoiceTranscript(ctx, player, message, joinedRoom, joinedRole)
		case "game.layout", "game.layout_request", "game.check_result":
			h.handleGameRelay(ctx, player, message, joinedRoom, joinedRole)
		case "webrtc.offer", "webrtc.answer", "webrtc.ice_candidate":
			h.handleWebRTCSignal(ctx, player, message, joinedRoom, joinedRole)
		default:
			_ = wsjson.Write(ctx, conn, model.ServerMessage{
				Type:    "error",
				Message: "unknown message type",
			})
		}

	}
}

func (h *Hub) handleLobbyRole(ctx context.Context, conn *websocket.Conn, message model.ClientMessage, subscribedLobby string) {
	userID, err := auth.ParseJWT(message.Token)
	if err != nil {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "invalid or missing token"})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(message.RoomCode))
	if code == "" || code != subscribedLobby {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "subscribe to this lobby before selecting a role"})
		return
	}

	if err := db.SelectLobbyRole(ctx, h.db, code, userID, message.Role); err != nil {
		messageText := "could not select role"
		switch {
		case errors.Is(err, db.ErrNotInLobby):
			messageText = "you have not joined this lobby"
		case errors.Is(err, db.ErrInvalidRole):
			messageText = "invalid role"
		case errors.Is(err, db.ErrRoleTaken):
			messageText = "that role is already taken"
		}
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: messageText})
		return
	}

	h.mu.Lock()
	delete(h.lobbyReady[code], userID)
	h.mu.Unlock()
	h.PublishLobbyUpdate(ctx, code)
}

func (h *Hub) handleLobbyReady(ctx context.Context, conn *websocket.Conn, message model.ClientMessage, subscribedLobby, subscribedUserID string) {
	if subscribedLobby == "" || subscribedUserID == "" {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "subscribe to a lobby before readying up"})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(message.RoomCode))
	if code == "" {
		code = subscribedLobby
	}
	if code != subscribedLobby {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "ready message is for a different lobby"})
		return
	}

	players, err := db.ListLobbyPlayers(ctx, h.db, code)
	if err != nil {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "could not load lobby"})
		return
	}

	hasRole := false
	for _, player := range players {
		if player.UserID == subscribedUserID {
			hasRole = player.Role == db.RoleMissionControl || player.Role == db.RoleOnSite
			break
		}
	}
	if !hasRole {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "select a role before readying up"})
		return
	}

	h.mu.Lock()
	if message.Ready && h.voiceRequired && !h.voiceConnected[code][subscribedUserID] {
		h.mu.Unlock()
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "connect your microphone before readying up"})
		return
	}
	if h.lobbyReady[code] == nil {
		h.lobbyReady[code] = make(map[string]bool)
	}
	if message.Ready {
		h.lobbyReady[code][subscribedUserID] = true
	} else {
		delete(h.lobbyReady[code], subscribedUserID)
	}
	start := len(h.lobbyReady[code]) == db.LobbyCapacity && !h.lobbyStarting[code] && !h.lobbyStarted[code]
	if start {
		h.lobbyStarting[code] = true
	}
	h.mu.Unlock()

	h.PublishLobbyUpdate(ctx, code)
	if start {
		go h.startLobbyCountdown(code)
	}
}

func (h *Hub) startLobbyCountdown(code string) {
	for countdown := 5; countdown >= 0; countdown-- {
		h.mu.Lock()
		stillReady := len(h.lobbyReady[code]) == db.LobbyCapacity
		if !stillReady || countdown == 0 {
			delete(h.lobbyStarting, code)
		}
		if stillReady && countdown == 0 {
			// Decided under the same lock as the last ready check: a player who leaves now is
			// either still removed from the lobby, or counted as part of the started match.
			h.lobbyStarted[code] = true
		}
		h.mu.Unlock()
		if !stillReady {
			h.PublishLobbyUpdate(context.Background(), code)
			return
		}

		h.broadcastLobbyMessage(code, model.ServerMessage{
			Type:      "lobby.countdown",
			RoomCode:  code,
			Countdown: countdown,
			Message:   "match starting",
		})
		if countdown > 0 {
			time.Sleep(time.Second)
		}
	}

	h.broadcastLobbyMessage(code, model.ServerMessage{
		Type:     "lobby.started",
		RoomCode: code,
		Message:  "match started",
	})
	h.startTranscript(code)
	time.AfterFunc(h.gameJoinTimeout, func() { h.abandonIfNotJoined(code) })
}

// abandonIfNotJoined cleans up a started match that never began because a player did not reach
// the game room (closed the tab, lost the connection while loading). Without it the lobby would
// stay "active" in the database forever and the other player would wait in the room alone.
func (h *Hub) abandonIfNotJoined(code string) {
	h.mu.Lock()
	room := h.rooms[code]
	if room != nil && !room.startedAt.IsZero() {
		// Both players joined: the round runs and finishRoom cleans up.
		h.mu.Unlock()
		return
	}
	delete(h.lobbyStarted, code)
	var waiting []*Player
	if room != nil {
		for _, player := range room.players {
			waiting = append(waiting, player)
		}
		delete(h.rooms, code)
	}
	h.mu.Unlock()

	log.Printf("match %s abandoned: not every player joined the game in time", code)
	// The round never ran: stop the live transcript that started with it.
	h.endTranscript(code)
	if h.AbandonMatch != nil {
		if err := h.AbandonMatch(code); err != nil {
			log.Printf("failed to abandon lobby %s: %v", code, err)
		}
	}
	for _, player := range waiting {
		_ = player.send(context.Background(), model.ServerMessage{
			Type:     "player.disconnected",
			RoomCode: code,
			Message:  "The other player did not join the game",
		})
	}
}

func (h *Hub) handleLobbySubscribe(ctx context.Context, conn *websocket.Conn, message model.ClientMessage, watcherID string, subscribedLobby, subscribedUserID *string) {
	userID, err := auth.ParseJWT(message.Token)
	if err != nil {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "invalid or missing token"})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(message.RoomCode))
	if code == "" {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "lobby.subscribe requires roomCode"})
		return
	}

	players, err := db.ListLobbyPlayers(ctx, h.db, code)
	if err != nil {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "could not load lobby"})
		return
	}
	member := false
	for _, lobbyPlayer := range players {
		if lobbyPlayer.UserID == userID {
			member = true
			break
		}
	}
	if !member {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{Type: "error", Message: "you have not joined this lobby via the API"})
		return
	}

	h.mu.Lock()
	if *subscribedLobby != "" && *subscribedLobby != code {
		h.removeLobbyWatcherLocked(*subscribedLobby, watcherID)
	}
	if h.lobbyWatchers[code] == nil {
		h.lobbyWatchers[code] = make(map[string]*LobbyWatcher)
	}
	h.lobbyWatchers[code][watcherID] = &LobbyWatcher{id: watcherID, conn: conn}
	*subscribedLobby = code
	*subscribedUserID = userID
	h.mu.Unlock()

	h.sendLobbyUpdate(ctx, code, []*websocket.Conn{conn})
}

func (h *Hub) PublishLobbyUpdate(ctx context.Context, code string) {
	h.mu.Lock()
	watchers := h.lobbyWatchers[code]
	connections := make([]*websocket.Conn, 0, len(watchers))
	for _, watcher := range watchers {
		connections = append(connections, watcher.conn)
	}
	h.mu.Unlock()
	h.sendLobbyUpdate(ctx, strings.ToUpper(strings.TrimSpace(code)), connections)
}

func (h *Hub) sendLobbyUpdate(ctx context.Context, code string, connections []*websocket.Conn) {
	if h.db == nil {
		return
	}
	players, err := db.ListLobbyPlayers(ctx, h.db, code)
	if err != nil {
		log.Printf("failed to load lobby players for %s: %v", code, err)
		return
	}
	messagePlayers := make([]model.LobbyPlayer, 0, len(players))
	for _, player := range players {
		h.mu.Lock()
		ready := h.lobbyReady[code][player.UserID]
		voiceConnected := h.voiceConnected[code][player.UserID]
		h.mu.Unlock()
		messagePlayers = append(messagePlayers, model.LobbyPlayer{
			UserID:         player.UserID,
			Username:       player.Username,
			Role:           player.Role,
			Ready:          ready,
			VoiceConnected: voiceConnected,
		})
	}
	voiceRequired := h.voiceRequired
	message := model.ServerMessage{Type: "lobby.updated", RoomCode: code, Players: messagePlayers, Message: "lobby updated", VoiceRequired: &voiceRequired}
	h.writeLobbyMessage(ctx, connections, message, code)
}

func (h *Hub) broadcastLobbyMessage(code string, message model.ServerMessage) {
	h.mu.Lock()
	watchers := h.lobbyWatchers[code]
	connections := make([]*websocket.Conn, 0, len(watchers))
	for _, watcher := range watchers {
		connections = append(connections, watcher.conn)
	}
	h.mu.Unlock()
	h.writeLobbyMessage(context.Background(), connections, message, code)
}

func (h *Hub) writeLobbyMessage(ctx context.Context, connections []*websocket.Conn, message model.ServerMessage, code string) {
	for _, conn := range connections {
		if err := wsjson.Write(ctx, conn, message); err != nil {
			log.Printf("lobby message failed for %s: %v", code, err)
		}
	}
}

func (h *Hub) leaveLobby(code, userID, watcherID string) {
	if code == "" || userID == "" {
		return
	}

	h.mu.Lock()
	matchStarted := h.lobbyStarted[code]
	h.removeLobbyWatcherLocked(code, watcherID)
	delete(h.lobbyReady[code], userID)
	if len(h.lobbyReady[code]) == 0 {
		delete(h.lobbyReady, code)
	}
	watchers := h.lobbyWatchers[code]
	connections := make([]*websocket.Conn, 0, len(watchers))
	for _, watcher := range watchers {
		connections = append(connections, watcher.conn)
	}
	h.mu.Unlock()

	if !matchStarted {
		if err := db.RemoveDisconnectedParticipant(context.Background(), h.db, code, userID); err != nil {
			log.Printf("failed to remove disconnected lobby participant: %v", err)
			return
		}
	}

	message := model.ServerMessage{
		Type:    "player.disconnected",
		Message: "A player disconnected from the lobby",
	}
	for _, connection := range connections {
		if err := wsjson.Write(context.Background(), connection, message); err != nil {
			log.Printf("disconnect notification failed for lobby %s: %v", code, err)
		}
	}
	h.sendLobbyUpdate(context.Background(), code, connections)
}

func (h *Hub) removeLobbyWatcherLocked(code, watcherID string) {
	watchers := h.lobbyWatchers[code]
	delete(watchers, watcherID)
	if len(watchers) == 0 {
		delete(h.lobbyWatchers, code)
	}
}

func (h *Hub) handleRoomJoin(
	ctx context.Context,
	conn *websocket.Conn,
	player *Player,
	message model.ClientMessage,
	joinedRoom *string,
	joinedRole *string,
) {
	userID, err := auth.ParseJWT(message.Token)
	if err != nil {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: "invalid or missing token",
		})
		return
	}

	if strings.TrimSpace(message.RoomCode) == "" {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: "room.join requires roomCode",
		})
		return
	}

	if *joinedRoom != "" {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: "this connection already joined room " + *joinedRoom,
		})
		return
	}

	roomCode := strings.ToUpper(strings.TrimSpace(message.RoomCode))

	_, role, err := h.roles.GetParticipantRole(ctx, roomCode, userID)
	if err != nil {
		msg := "could not join room"
		switch {
		case errors.Is(err, db.ErrNotInLobby):
			msg = "you have not joined this lobby via the API"
		case errors.Is(err, db.ErrLobbyNotStarted):
			msg = "lobby is not full yet"
		case errors.Is(err, db.ErrLobbyFinished):
			msg = "this match is already over"
		}
		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: msg,
		})
		return
	}
	if role != db.RoleMissionControl && role != db.RoleOnSite {
		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: "invalid role assigned",
		})
		return
	}

	h.mu.Lock()

	room, exists := h.rooms[roomCode]
	if !exists {
		room = &Room{
			code:                roomCode,
			players:             make(map[string]*Player),
			completedObjectives: make(map[string]bool),
			objectPositions:     game.InitialObjectPositions(),
		}
		h.rooms[roomCode] = room
	}

	// The same user joining again (a reconnect, or a new tab) takes over the role. Their old
	// connection may be dead without the server knowing yet, so it must not block the rejoin.
	old := room.players[role]
	if old != nil && old.userID != userID {
		h.mu.Unlock()

		_ = wsjson.Write(ctx, conn, model.ServerMessage{
			Type:    "error",
			Message: "this role is already connected",
		})
		return
	}

	reconnected := false
	if timer := room.leaveTimers[role]; timer != nil {
		timer.Stop()
		delete(room.leaveTimers, role)
		delete(room.away, role)
		reconnected = true
	}
	// Everyone is back: the round clock runs again from where it stopped.
	if reconnected && len(room.leaveTimers) == 0 {
		h.resumeRoundLocked(room)
	}

	player.userID = userID
	room.players[role] = player
	var partner *Player
	for otherRole, other := range room.players {
		if otherRole != role {
			partner = other
		}
	}

	if len(room.players) == 2 && room.roundDeadline.IsZero() {
		room.roundDeadline = time.Now().Add(game.RoundDuration)
		room.startedAt = time.Now()
		room.endTimer = time.AfterFunc(game.RoundDuration+roundGracePeriod, func() {
			h.finishRoom(room, db.EndTimeUp)
		})
	}

	*joinedRoom = room.code
	*joinedRole = role
	playerCount := len(room.players)

	completedObjectives := game.CompletedObjectiveIDs(room.completedObjectives)
	objectPositions := game.CopyObjectPositions(room.objectPositions)
	remaining := roomRemainingSeconds(room)
	paused := !room.pausedAt.IsZero()
	waitSeconds := reconnectSecondsLeft(room)
	failedChecks := room.failedChecks

	h.mu.Unlock()

	if old != nil {
		// Its read loop ends and leaveRoom ignores it, because the role now has a different player.
		old.conn.CloseNow()
	}
	if reconnected && partner != nil {
		if err := partner.send(context.Background(), model.ServerMessage{
			Type:             "player.reconnected",
			RoomCode:         room.code,
			Message:          "Your partner is back",
			RemainingSeconds: remaining,
			Paused:           paused,
		}); err != nil {
			log.Printf("reconnect notification failed for player %s: %v", partner.id, err)
		}
	}

	log.Printf("player %s joined room %s as %s (%d/2)", player.id, room.code, role, playerCount)

	if err := wsjson.Write(ctx, conn, model.ServerMessage{
		Type:                "room.joined",
		RoomCode:            room.code,
		PlayerID:            player.id,
		Role:                role,
		CompletedObjectives: completedObjectives,
		ObjectPositions:     objectPositions,
		Message:             "room joined",
		RemainingSeconds:    remaining,
		FailedChecks:        failedChecks,
		Paused:              paused,
		ReconnectSeconds:    waitSeconds,
	}); err != nil {
		log.Printf("websocket response failed: %v", err)
	}
}

func (h *Hub) handleObjectMoved(
	ctx context.Context,
	player *Player,
	message model.ClientMessage,
	joinedRoom string,
	joinedRole string,
) {
	if joinedRoom == "" {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "join a room before sending game events",
		})
		return
	}

	if joinedRole != db.RoleOnSite {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "only on_site can move objects",
		})
		return
	}

	h.mu.Lock()

	room := h.rooms[joinedRoom]
	if room == nil {
		h.mu.Unlock()

		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "room no longer exists",
		})
		return
	}

	if roomExpired(room) {
		completedObjectives := game.CompletedObjectiveIDs(room.completedObjectives)
		objectPositions := game.CopyObjectPositions(room.objectPositions)
		remaining := roomRemainingSeconds(room)

		players := make([]*Player, 0, len(room.players))
		for _, roomPlayer := range room.players {
			players = append(players, roomPlayer)
		}

		h.mu.Unlock()

		go h.finishRoom(room, db.EndTimeUp)

		expiredMessage := model.ServerMessage{
			Type:                "game.round_expired",
			RoomCode:            joinedRoom,
			CompletedObjectives: completedObjectives,
			ObjectPositions:     objectPositions,
			RemainingSeconds:    remaining,
			Message:             "round expired",
		}

		for _, roomPlayer := range players {
			if err := roomPlayer.send(ctx, expiredMessage); err != nil {
				log.Printf("round expiry update failed for player %s: %v", roomPlayer.id,
					err)
			}
		}

		return
	}

	room.objectPositions[message.ObjectID] = model.Position{
		X: message.X,
		Y: message.Y,
	}

	room.completedObjectives =
		game.CompletedObjectivesFromPositions(room.objectPositions)

	completedObjectives := game.CompletedObjectiveIDs(room.completedObjectives)
	objectPositions := game.CopyObjectPositions(room.objectPositions)
	remaining := roomRemainingSeconds(room)

	messageType := "game.state_updated"
	stateMessage := "object moved"

	if game.AllObjectivesCompleted(room.completedObjectives) {
		messageType = "game.round_completed"
		stateMessage = "round completed"
	}

	players := make([]*Player, 0, len(room.players))
	for _, roomPlayer := range room.players {
		players = append(players, roomPlayer)
	}

	h.mu.Unlock()

	if messageType == "game.round_completed" {
		go h.finishRoom(room, db.EndSolved)
	}

	log.Printf("object moved in room %s: %s to (%d,%d)", joinedRoom,
		message.ObjectID, message.X, message.Y)

	stateUpdate := model.ServerMessage{
		Type:                messageType,
		RoomCode:            joinedRoom,
		CompletedObjectives: completedObjectives,
		Message:             stateMessage,
		ObjectPositions:     objectPositions,
		RemainingSeconds:    remaining,
	}

	for _, roomPlayer := range players {
		if err := roomPlayer.send(ctx, stateUpdate); err != nil {
			log.Printf("state update failed for player %s: %v", roomPlayer.id, err)
		}
	}
}

func (h *Hub) handleVoiceTranscript(
	ctx context.Context,
	player *Player,
	message model.ClientMessage,
	joinedRoom string,
	joinedRole string,
) {
	if joinedRoom == "" {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "join a room before sending transcript events",
		})
		return
	}
	text := strings.TrimSpace(message.Text)
	if text == "" {
		return
	}

	h.mu.Lock()

	room := h.rooms[joinedRoom]
	if room == nil {
		h.mu.Unlock()

		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "room no longer exists",
		})
		return
	}

	players := make([]*Player, 0, len(room.players))
	for _, roomPlayer := range room.players {
		players = append(players, roomPlayer)
	}

	h.mu.Unlock()

	transcriptMessage := model.ServerMessage{
		Type:     "voice.transcript",
		RoomCode: joinedRoom,
		PlayerID: player.id,
		Role:     joinedRole,
		Text:     text,
		IsFinal:  message.IsFinal,
		Message:  "transcript received",
	}

	for _, roomPlayer := range players {
		if err := roomPlayer.send(ctx, transcriptMessage); err != nil {
			log.Printf("transcript broadcast failed for player %s: %v", roomPlayer.id, err)
		}
	}
}

func (h *Hub) handleWebRTCSignal(ctx context.Context, player *Player, message model.ClientMessage, joinedRoom, joinedRole string) {
	if joinedRoom == "" {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "join a room before starting voice signaling",
		})
		return
	}

	h.mu.Lock()

	room := h.rooms[joinedRoom]
	if room == nil {
		h.mu.Unlock()
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "room no longer exists",
		})
		return
	}

	// Signals go to the other player in the room, never back to the sender.
	targetRole := db.RoleMissionControl
	if joinedRole == db.RoleMissionControl {
		targetRole = db.RoleOnSite
	}
	target := room.players[targetRole]

	h.mu.Unlock()

	if target == nil {
		return
	}

	if err := target.send(ctx, model.ServerMessage{
		Type:      message.Type,
		SDP:       message.SDP,
		Candidate: message.Candidate,
		FromRole:  joinedRole,
	}); err != nil {
		log.Printf("webrtc singal realy failed for player %s: %v", target.id, err)
	}
}

// gameRelaySenders lists which role may send each relayed game message.
// The game client builds the puzzle and checks the answer; the server only
// forwards the payload to the other player in the room.
var gameRelaySenders = map[string]string{
	"game.layout":         db.RoleOnSite,         // on_site's current furniture layout
	"game.layout_request": db.RoleMissionControl, // ask on_site to (re)send its layout
	"game.check_result":   db.RoleMissionControl, // result of mission control's check
}

func (h *Hub) handleGameRelay(ctx context.Context, player *Player, message model.ClientMessage, joinedRoom, joinedRole string) {
	if joinedRoom == "" {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: "join a room before sending game events",
		})
		return
	}

	if gameRelaySenders[message.Type] != joinedRole {
		_ = player.send(ctx, model.ServerMessage{
			Type:    "error",
			Message: message.Type + " can only be sent by " + gameRelaySenders[message.Type],
		})
		return
	}

	targetRole := db.RoleMissionControl
	if joinedRole == db.RoleMissionControl {
		targetRole = db.RoleOnSite
	}

	h.mu.Lock()
	room := h.rooms[joinedRoom]
	var target *Player
	if room != nil {
		target = room.players[targetRole]
	}
	h.mu.Unlock()

	if room != nil && message.Type == "game.check_result" {
		h.recordCheckResult(room, message.Payload)
	}

	if target == nil {
		return
	}

	if err := target.send(ctx, model.ServerMessage{
		Type:     message.Type,
		RoomCode: joinedRoom,
		FromRole: joinedRole,
		Payload:  message.Payload,
	}); err != nil {
		log.Printf("game relay failed for player %s: %v", target.id, err)
	}
}

// recordCheckResult ends the round when mission control's check solved the puzzle (won), or when
// the team used up all checks (lost). The server counts the wrong checks itself instead of
// trusting the attemptsLeft the client sends.
func (h *Hub) recordCheckResult(room *Room, payload json.RawMessage) {
	var result struct {
		Solved bool `json:"solved"`
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		return
	}

	h.mu.Lock()
	if room.finished || room.startedAt.IsZero() {
		h.mu.Unlock()
		return
	}
	expired := room.pausedAt.IsZero() && time.Now().After(room.roundDeadline.Add(roundGracePeriod))
	if !result.Solved {
		room.failedChecks++
	}
	outOfChecks := room.failedChecks >= game.MaxCheckAttempts
	h.mu.Unlock()

	switch {
	case expired:
		go h.finishRoom(room, db.EndTimeUp)
	case result.Solved:
		go h.finishRoom(room, db.EndSolved)
	case outOfChecks:
		go h.finishRoom(room, db.EndOutOfChecks)
	}
}

// finishRoom saves the round to the match history of both players. Only the first call per room
// does anything, so a solved round cannot later turn into a loss when the timer fires.
func (h *Hub) finishRoom(room *Room, endReason string) {
	h.mu.Lock()
	if room.finished || room.startedAt.IsZero() {
		h.mu.Unlock()
		return
	}
	room.finished = true
	if room.endTimer != nil {
		room.endTimer.Stop()
	}
	delete(h.lobbyStarted, room.code)
	startedAt := room.startedAt
	if !room.pausedAt.IsZero() {
		// Ended during a pause: the pause is not playing time either (see resumeRoundLocked).
		startedAt = startedAt.Add(time.Since(room.pausedAt))
	}
	failedChecks := room.failedChecks
	h.mu.Unlock()

	defer h.endTranscript(room.code)

	if h.SaveMatch == nil {
		return
	}
	if err := h.SaveMatch(room.code, startedAt, time.Now(), endReason, failedChecks); err != nil {
		log.Printf("failed to save match for room %s: %v", room.code, err)
		return
	}
	log.Printf("saved match for room %s (%s)", room.code, endReason)
}

// leaveRoom frees the role but keeps it for the player for ReconnectGrace: the partner first gets
// player.reconnecting, and only player.disconnected if nobody came back in time (giveUpOnPlayer).
func (h *Hub) leaveRoom(roomCode string, role string, playerID string) {
	if roomCode == "" || role == "" {
		return
	}

	h.mu.Lock()
	room, exists := h.rooms[roomCode]
	if !exists {
		h.mu.Unlock()
		return
	}

	player, exists := room.players[role]
	if !exists || player.id != playerID {
		h.mu.Unlock()
		return
	}

	delete(room.players, role)
	if room.leaveTimers == nil {
		room.leaveTimers = make(map[string]*time.Timer)
	}
	room.leaveTimers[role] = time.AfterFunc(h.ReconnectGrace, func() { h.giveUpOnPlayer(room, role) })
	if room.away == nil {
		room.away = make(map[string]awaySeat)
	}
	room.away[role] = awaySeat{userID: player.userID, until: time.Now().Add(h.ReconnectGrace)}
	// Nobody loses round time while their partner is away.
	h.pauseRoundLocked(room)
	remaining := roomRemainingSeconds(room)
	paused := !room.pausedAt.IsZero()
	waitSeconds := reconnectSecondsLeft(room)
	remainingPlayers := playersOf(room)
	h.mu.Unlock()

	log.Printf("player %s dropped from room %s as %s, waiting %s for a reconnect", playerID, roomCode, role, h.ReconnectGrace)
	h.notifyPlayers(remainingPlayers, model.ServerMessage{
		Type:             "player.reconnecting",
		RoomCode:         roomCode,
		Message:          "Your partner lost the connection",
		RemainingSeconds: remaining,
		Paused:           paused,
		ReconnectSeconds: waitSeconds,
	})
}

// pauseRoundLocked stops the round clock while a player is away. The caller holds h.mu.
// A round that has not started (one player still loading) or is already over has no clock to stop.
func (h *Hub) pauseRoundLocked(room *Room) {
	if room.finished || room.startedAt.IsZero() || !room.pausedAt.IsZero() {
		return
	}
	room.pausedAt = time.Now()
	room.pausedLeft = max(time.Until(room.roundDeadline), 0)
	if room.endTimer != nil {
		room.endTimer.Stop()
	}
}

// resumeRoundLocked starts the round clock again with the time that was left when it stopped.
// The caller holds h.mu.
func (h *Hub) resumeRoundLocked(room *Room) {
	if room.pausedAt.IsZero() {
		return
	}
	// Moving the start by the pause keeps it out of the round's duration, so the XP for a fast
	// round (game.MatchXP) and the match history count only the time actually played.
	room.startedAt = room.startedAt.Add(time.Since(room.pausedAt))
	room.pausedAt = time.Time{}
	if room.finished {
		return
	}
	room.roundDeadline = time.Now().Add(room.pausedLeft)
	room.endTimer = time.AfterFunc(room.pausedLeft+roundGracePeriod, func() {
		h.finishRoom(room, db.EndTimeUp)
	})
}

// roomRemainingSeconds is the round time left; it stands still during a pause. The caller holds h.mu.
func roomRemainingSeconds(room *Room) int {
	if !room.pausedAt.IsZero() {
		return int(room.pausedLeft.Seconds())
	}
	return game.RemainingSeconds(room.roundDeadline)
}

// roomExpired reports whether the round time is used up; never during a pause. The caller holds h.mu.
func roomExpired(room *Room) bool {
	return room.pausedAt.IsZero() && game.RoundExpired(room.roundDeadline)
}

// reconnectSecondsLeft is how long the room still waits for a dropped player (0 when nobody is
// away), rounded up so the clients' countdown does not show 0 while the server still waits.
// The caller holds h.mu.
func reconnectSecondsLeft(room *Room) int {
	var latest time.Time
	for _, seat := range room.away {
		if seat.until.After(latest) {
			latest = seat.until
		}
	}
	return secondsUntil(latest)
}

// secondsUntil rounds up, and is 0 for a time that has passed.
func secondsUntil(t time.Time) int {
	left := time.Until(t)
	if left <= 0 {
		return 0
	}
	return int((left + time.Second - 1) / time.Second)
}

// RejoinInfo is a running round the user dropped out of and can still go back to.
type RejoinInfo struct {
	Code        string `json:"code"`
	Role        string `json:"role"`
	SecondsLeft int    `json:"secondsLeft"`
}

// RejoinableMatch finds the round the user dropped out of (lost connection, closed the tab or
// pressed Leave) while the room still holds their role (ReconnectGrace).
func (h *Hub) RejoinableMatch(userID string) (RejoinInfo, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for code, room := range h.rooms {
		if room.finished {
			continue
		}
		for role, seat := range room.away {
			if seat.userID != userID {
				continue
			}
			if left := secondsUntil(seat.until); left > 0 {
				return RejoinInfo{Code: code, Role: role, SecondsLeft: left}, true
			}
		}
	}
	return RejoinInfo{}, false
}

// giveUpOnPlayer runs when a dropped player did not come back within ReconnectGrace. The match
// cannot go on without them, so it is closed for everyone: saved as lost, the room removed, and
// nobody is offered a way back (RejoinableMatch). Otherwise the partner, who is sent back to the
// lobby and so drops out of the room too, could rejoin the round alone.
func (h *Hub) giveUpOnPlayer(room *Room, role string) {
	h.mu.Lock()
	if room.leaveTimers[role] == nil { // came back just before the timer fired
		h.mu.Unlock()
		return
	}
	for otherRole, timer := range room.leaveTimers {
		timer.Stop()
		delete(room.leaveTimers, otherRole)
	}
	room.away = nil
	remainingPlayers := playersOf(room)
	if h.rooms[room.code] == room {
		delete(h.rooms, room.code)
		log.Printf("room %s closed: a player did not come back in time", room.code)
	}
	h.mu.Unlock()

	// Saves the round (only if it had started and is not saved yet), which also marks the lobby
	// completed in the database.
	h.finishRoom(room, db.EndTimeUp)

	h.notifyPlayers(remainingPlayers, model.ServerMessage{
		Type:     "player.disconnected",
		RoomCode: room.code,
		Message:  "A player left the game",
	})
}

// playersOf lists the connected players of a room. The caller holds h.mu.
func playersOf(room *Room) []*Player {
	players := make([]*Player, 0, len(room.players))
	for _, p := range room.players {
		players = append(players, p)
	}
	return players
}

func (h *Hub) notifyPlayers(players []*Player, message model.ServerMessage) {
	for _, p := range players {
		if err := p.send(context.Background(), message); err != nil {
			log.Printf("%s notification failed for player %s: %v", message.Type, p.id, err)
		}
	}
}

// keepAlive pings the connection and closes it when the other side stops answering, so the read
// loop ends and the usual leave handling runs.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				conn.CloseNow()
				return
			}
		}
	}
}

func (p *Player) send(ctx context.Context, message model.ServerMessage) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()

	return wsjson.Write(ctx, p.conn, message)
}

func newPlayerID() (string, error) {
	bytes := make([]byte, 4) // Four bytes produce eight hexadecimal characters (player_e4a91c8f)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return "player_" + hex.EncodeToString(bytes), nil
}
