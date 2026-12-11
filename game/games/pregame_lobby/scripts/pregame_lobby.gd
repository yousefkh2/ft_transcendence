extends Control

@onready var lobby_code: Label = $lobby_code_interface/lobby_code
@onready var game_type: Label = $create_lobby_interface/game_type
@onready var lobby_lang: Label = $create_lobby_interface/lobby_lang
@onready var user_name: Label = $player_data/User_name
@onready var user_rank: Label = $player_data/User_rank
@onready var user_pfp: TextureRect = $player_data/User_pfp
@onready var message: RichTextLabel = $messages_terminal/message

const MISSION_CONTROL_SCENE := "res://games/livingroom/mission_control.tscn"
const ON_SITE_SCENE := "res://games/livingroom/on_site.tscn"
const READY_GREEN := Color(0.2, 0.85, 0.25)

var local_role := ""
var local_ready := false
var match_started := false
# Sent by the server (VOICE_REQUIRED); until then assume the microphone is needed.
var voice_required := true

@onready var _client : web_socket_client = $web_socket_client

func _ready() -> void:
	
	
	lobby_code.text = GameState.lobby_code
	user_name.text = GameState.player_name
	user_rank.text = GameState.level_text()
	GameState.apply_avatar(user_pfp)
	_select_lobby_game_type()
	_select_lobby_language()
	
	
	_build_player_lobby_list([GameState.player_name])

	# Talk to the other player while in the lobby; readying up needs a connected microphone.
	GameState.voice_status_changed.connect(_on_voice_status_changed)
	GameState.voice_join(GameState.lobby_code)
	_on_voice_status_changed(GameState.voice_status)
	
	_connect_to_matchmaking_server()

func _translate_error(error_message: String) -> String:
	match error_message:
		"that role is already taken":
			return tr("_PRE_ERR_ROLE_TAKEN_")
		"connect your microphone before readying up":
			return tr("_PRE_VOICE_REQUIRED_")
		"select a role before readying up":
			return tr("_PRE_SELECT_ROLE_FIRST_")
		_:
			# Other server messages are technical and in English: log them, show a translated text.
			GameState.log_error("Lobby error: " + error_message)
			return tr("_ERR_GENERIC_")

func _select_lobby_game_type():
	var gt = GameState.game_mode
	match gt:
		"apartment_setup":
			game_type.text = tr("_PRE_LIVING_ROOM_")
		_:
			game_type.text = tr("_PRE_UNKNOWN_GAME_")

func _select_lobby_language():
	var lang = GameState.game_lang
	match lang:
		"en":
			lobby_lang.text = tr("_LANG_EN_")
		"tr":
			lobby_lang.text = tr("_LANG_TR_")
		"de":
			lobby_lang.text = tr("_LANG_DE_")
		"pl":
			lobby_lang.text = tr("_LANG_PL_")
		_:
			lobby_lang.text = tr("_PRE_UNKNOWN_LANG_")
	

func _send_message(message_to_send):
	var json_message = JSON.stringify(message_to_send)
	_client.send(json_message)

func _connect_to_matchmaking_server():
	var websocket_url := GameState.ws_url("/ws/lobby")
	var error = _client.connect_to_url(websocket_url)
	if (error != OK):
		pass

func _process_received_message(raw_message):
	if typeof(raw_message) != TYPE_STRING:
		return

	var response_msg = JSON.parse_string(raw_message)
	if typeof(response_msg) != TYPE_DICTIONARY:
		return

	match response_msg.get("type", ""):
		"lobby.updated":
			_update_lobby_state(response_msg)
		"lobby.countdown":
			message.text = tr("_PRE_COUNTDOWN_").format({"n": int(response_msg.get("countdown", 0))})
		"lobby.started":
			_load_role_scene()
		"player.disconnected":
			message.text = tr("_PRE_PLAYER_LEFT_")
		"error":
			var server_message = str(response_msg.get("message", "unknown error"))
			message.text = _translate_error(server_message)
		_:
			pass

func _update_lobby_state(response_msg: Dictionary) -> void:
	if response_msg.has("voiceRequired"):
		voice_required = bool(response_msg.get("voiceRequired"))
	var players = response_msg.get("players", [])
	if players is Array:
		_build_player_lobby_list(players)
				

func _build_player_lobby_list(match_players):
	for team_child in $Lobby_state/on_site_player.get_children():
		team_child.queue_free()
		
	for team_child in $Lobby_state/controll_player.get_children():
		team_child.queue_free()
		
	for team_child in $Lobby_state/no_role_player.get_children():
		team_child.queue_free()
	
	for player in match_players:
		var player_label := Label.new()
		var role := ""
		var is_ready := false
		var has_voice := true
		if player is Dictionary:
			player_label.text = str(player.get("username", player.get("userId", "Unknown player")))
			role = str(player.get("role", "")).strip_edges().to_lower()
			is_ready = bool(player.get("ready", false))
			has_voice = bool(player.get("voiceConnected", true))
			if player_label.text == GameState.player_name:
				local_role = role
				local_ready = is_ready
				$create_lobby_interface/start.text = tr("_PRE_UNREADY_") if local_ready else tr("_PRE_READY_")
		else:
			player_label.text = str(player)
		player_label.custom_minimum_size = Vector2(260.0, 60.0)
		player_label.add_theme_font_override("font", preload("res://game_files/fonts/GrapeSoda.ttf"))
		player_label.add_theme_font_size_override("font_size", 48)
		player_label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		if is_ready:
			player_label.add_theme_color_override("font_color", READY_GREEN)
		# Players without a connected microphone are shown faded, but only when voice is required.
		if voice_required and not has_voice:
			player_label.modulate.a = 0.45
		
		match role:
			"on_site":
				$Lobby_state/on_site_player.add_child(player_label)
			"mission_control":
				$Lobby_state/controll_player.add_child(player_label)
			_:
				$Lobby_state/no_role_player.add_child(player_label)
		
	
func _on_websocket_message_recieved(message):
	_process_received_message(message)
	
func _on_websocket_client_connection_close():
	pass

func _on_websocket_client_connected_to_server():

	_send_message({
		"type": "lobby.subscribe",
		"roomCode": GameState.lobby_code,
		"token": GameState.auth_token,
	})
	

func _on_lobby_button_pressed() -> void:
	get_tree().change_scene_to_file("res://games/lobby/lobby.tscn")


func _on_ready_button_pressed() -> void:
	if _client.get_socket().get_ready_state() != WebSocketPeer.STATE_OPEN:
		message.text = tr("_PRE_NOT_CONNECTED_")
		return
	if local_role == "":
		message.text = tr("_PRE_SELECT_ROLE_FIRST_")
		return
	# The server checks this too; outside the website (Godot editor) it decides alone.
	if not local_ready and voice_required and GameState.voice_status != "unavailable" and not GameState.voice_connected():
		message.text = tr("_PRE_VOICE_REQUIRED_")
		return

	local_ready = not local_ready
	$create_lobby_interface/start.text = tr("_PRE_UNREADY_") if local_ready else tr("_PRE_READY_")
	message.text = tr("_PRE_WAITING_OTHER_") if local_ready else tr("_PRE_NOT_READY_")
	_send_message({
		"type": "lobby.ready",
		"roomCode": GameState.lobby_code,
		"token": GameState.auth_token,
		"ready": local_ready,
	})


func _on_voice_status_changed(status: String) -> void:
	match status:
		"requesting-mic":
			message.text = tr("_PRE_VOICE_REQUESTING_")
		"mic-denied":
			message.text = tr("_PRE_VOICE_MIC_DENIED_")
		"waiting":
			message.text = tr("_PRE_VOICE_WAITING_")
		"connected":
			message.text = tr("_PRE_VOICE_CONNECTED_")
		"error":
			message.text = tr("_PRE_VOICE_ERROR_")
	# Losing the voice chat un-readies the player on the server; show that here too.
	if voice_required and status != "connected" and status != "unavailable" and local_ready:
		local_ready = false
		$create_lobby_interface/start.text = tr("_PRE_READY_")

func _load_role_scene() -> void:
	if match_started:
		return
	match_started = true
	match local_role:
		"mission_control":
			get_tree().change_scene_to_file(MISSION_CONTROL_SCENE)
		"on_site":
			get_tree().change_scene_to_file(ON_SITE_SCENE)
		_:
			match_started = false
			message.text = tr("_PRE_SELECT_ROLE_FIRST_")
 

func _process(delta: float) -> void:
	pass


func _on_send_websocket_message_pressed() -> void:
	var message = {
		"type": "lobby.subscribe",
		"roomCode": GameState.lobby_code,
		"token": GameState.auth_token,
	}
	_client.send_json(message)
	


func _on_join_no_role_button_pressed() -> void:
	_select_role("")
	$messages_terminal/message.text = "_PRE_SEL_NO_ROLE_"


func _on_join_on_site_button_pressed() -> void:
	_select_role("on_site")
	$messages_terminal/message.text = "_PRE_SEL_ON_SITE_"



func _on_join_mission_control_button_pressed() -> void:
	_select_role("mission_control")
	$messages_terminal/message.text = "_PRE_SEL_MIS_CON_"


func _select_role(role: String) -> void:
	if _client.get_socket().get_ready_state() != WebSocketPeer.STATE_OPEN:
		return

	_send_message({
		"type": "lobby.role",
		"roomCode": GameState.lobby_code,
		"role": role,
		"token": GameState.auth_token,
	})
	local_ready = false
	$create_lobby_interface/start.text = tr("_PRE_READY_")
