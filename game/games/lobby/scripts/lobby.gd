extends Control

@onready var create_lobby_interface: Panel = $create_lobby_interface
@onready var lobby_interface: Panel = $lobby_interface
@onready var http_request: HTTPRequest = $HTTPRequest
@onready var lobby_code_input: LineEdit = $lobby_interface/LineEdit
@onready var message_interface: Panel = $message_interface
@onready var message: RichTextLabel = $message_interface/message
@onready var user_name: Label = $Background/player_data/User_name
@onready var user_rank: Label = $Background/player_data/User_rank
@onready var user_pfp: TextureRect = $Background/player_data/User_pfp

var pre_game_lobby = "res://games/pregame_lobby/pregame_lobby.tscn"
var main_menu = "res://games/main_menu/menu.tscn"
var dev_game_select = "res://games/dev/dev_game_select.tscn"

const MISSION_CONTROL_SCENE := "res://games/livingroom/mission_control.tscn"
const ON_SITE_SCENE := "res://games/livingroom/on_site.tscn"
const GAME_FONT: FontFile = preload("res://game_files/fonts/GrapeSoda.ttf")
const ACCENT_YELLOW := Color(1, 0.76862746, 0.20392157, 1)
# The server may notice a dropped game connection a moment after we are back here (pressed Leave),
# so a "nothing to rejoin" answer is checked once more after this delay.
const REJOIN_RECHECK_SECONDS := 2.0

# "Back to your game" below the create lobby button: only while the server still holds our role
# in a round we dropped out of (lost connection, closed the tab or pressed Leave).
var rejoin_request: HTTPRequest
var rejoin_button: Button
var rejoin_info := {}
var rejoin_seconds_left := 0.0
var shown_rejoin_seconds := -1
var rejoin_rechecked := false

func _ready():
	create_lobby_interface.visible = false
	lobby_code_input.text_changed.connect(_on_lobby_code_text_changed)
	call_deferred("_show_pending_lobby_message")

	http_request.login_success.connect(_on_login_success)
	http_request.login_failed.connect(_on_login_failed)
	http_request.lobby_created.connect(_on_lobby_created)
	http_request.lobby_creation_failed.connect(_on_lobby_creation_failed)
	http_request.lobby_joined.connect(_on_lobby_joined)
	http_request.lobby_join_failed.connect(_on_lobby_join_failed)

	GameState.apply_avatar(user_pfp)
	GameState.avatar_changed.connect(_on_avatar_changed)
	# Back in the lobby list (left a lobby or finished a match): hang up the voice chat.
	GameState.voice_leave()
	http_request.login()
	

func _show_pending_lobby_message() -> void:
	if GameState.lobby_message == "":
		return
	message_interface.visible = true
	message.visible = true
	message.text = GameState.lobby_message
	GameState.lobby_message = ""

func _on_login_success() -> void:
	user_name.text = GameState.player_name
	user_rank.text = GameState.level_text()
	# The name is known now: the letter placeholder (player without a picture) shows it.
	GameState.apply_avatar(user_pfp)
	_check_rejoin()

func _on_avatar_changed() -> void:
	GameState.apply_avatar(user_pfp)

func _on_login_failed(message: String) -> void:
	GameState.log_error("Login failed: " + message)

func _on_back_button_pressed() -> void:
	create_lobby_interface.visible = false

func _on_create_lobby_pressed() -> void:
	create_lobby_interface.visible = true

func _on_lobby_button_pressed() -> void:
	get_tree().change_scene_to_file(main_menu)

func _on_select_dev_game_button_pressed() -> void:
	get_tree().change_scene_to_file(dev_game_select)

func _on_create_pressed() -> void:
	if GameState.lobby_locale != _get_active_language_code():
		message.text = tr("_LOBBY_LANGUAGE_MISMATCH_")
		return

	http_request.create_lobby()

func _get_active_language_code() -> String:
	match GameState.selected_locale:
		"GERMAN":
			return "de"
		"POLISH":
			return "pl"
		"TURKISH":
			return "tr"
		_:
			return "en"

func _on_lobby_created(code: String) -> void:
	get_tree().change_scene_to_file(pre_game_lobby)

func _on_lobby_creation_failed(message: String) -> void:
	# message is technical (it can contain the raw server response), so it only goes to the log.
	self.message.text = tr("_LOBBY_CREATE_FAILED_")
	GameState.log_error("Could not create lobby: " + message)

func _on_join_pressed() -> void:
	var code = lobby_code_input.text.strip_edges()
	if code == "":
		message.text = tr("_LOBBY_PLEASE_ENTER_CODE_")
		return
	http_request.join_lobby(code)

func _on_lobby_code_text_changed(new_text: String) -> void:
	var uppercase_text = new_text.to_upper()
	if new_text != uppercase_text:
		lobby_code_input.text = uppercase_text
		lobby_code_input.caret_column = uppercase_text.length()

func _on_lobby_joined(lobby_data: Dictionary) -> void:
	get_tree().change_scene_to_file(pre_game_lobby)

func _on_lobby_join_failed(message: String) -> void:
	GameState.log_error("Could not join lobby: " + message)

# --- Back to a running game ----------------------------------------------------

## Asks the server whether we dropped out of a round that still waits for us.
func _check_rejoin() -> void:
	if GameState.auth_token == "":
		return
	if not rejoin_request:
		rejoin_request = HTTPRequest.new()
		add_child(rejoin_request)
		rejoin_request.request_completed.connect(_on_rejoin_checked)
	rejoin_request.cancel_request()
	var headers := ["Authorization: Bearer " + GameState.auth_token]
	if rejoin_request.request(GameState.api_url() + "/api/v2/lobbies/rejoin", headers, HTTPClient.METHOD_GET) != OK:
		GameState.log_error("Rejoin check failed to send.")

func _on_rejoin_checked(result: int, response_code: int, _headers, body: PackedByteArray) -> void:
	if result != HTTPRequest.RESULT_SUCCESS or response_code != 200:
		_show_rejoin_button(false)
		# 204: nothing (yet). Ask once more in case the server had not noticed our drop yet.
		if response_code == 204 and not rejoin_rechecked:
			rejoin_rechecked = true
			get_tree().create_timer(REJOIN_RECHECK_SECONDS).timeout.connect(_check_rejoin)
		return
	var info = JSON.parse_string(body.get_string_from_utf8())
	if typeof(info) != TYPE_DICTIONARY:
		return
	var role := str(info.get("role", ""))
	var seconds := int(info.get("secondsLeft", 0))
	if str(info.get("code", "")) == "" or seconds <= 0 or (role != "mission_control" and role != "on_site"):
		return
	rejoin_info = info
	rejoin_seconds_left = float(seconds)
	shown_rejoin_seconds = -1
	_show_rejoin_button(true)

func _process(delta: float) -> void:
	if not rejoin_button or not rejoin_button.visible:
		return
	rejoin_seconds_left -= delta
	if rejoin_seconds_left <= 0.0:
		# The server gave our role away: the button would only lead to an error.
		_show_rejoin_button(false)
		return
	_update_rejoin_text()

func _update_rejoin_text() -> void:
	var seconds := ceili(rejoin_seconds_left)
	if seconds == shown_rejoin_seconds:
		return
	shown_rejoin_seconds = seconds
	rejoin_button.text = tr("_LOBBY_REJOIN_").format({"seconds": seconds})

func _show_rejoin_button(visible_now: bool) -> void:
	if not visible_now:
		if rejoin_button:
			rejoin_button.hide()
		return
	if not rejoin_button:
		rejoin_button = Button.new()
		rejoin_button.add_theme_font_override("font", GAME_FONT)
		rejoin_button.add_theme_font_size_override("font_size", 40)
		rejoin_button.add_theme_color_override("font_color", Color(0, 0, 0, 1))
		rejoin_button.add_theme_color_override("font_hover_color", Color(0, 0, 0, 1))
		rejoin_button.add_theme_color_override("font_pressed_color", Color(0, 0, 0, 1))
		rejoin_button.add_theme_stylebox_override("normal", _make_box(ACCENT_YELLOW))
		rejoin_button.add_theme_stylebox_override("hover", _make_box(Color(0.9079417, 0.9079417, 0.90794164, 1)))
		rejoin_button.add_theme_stylebox_override("pressed", _make_box(Color(0.79836667, 0.79836625, 0.7983663, 1)))
		rejoin_button.add_theme_stylebox_override("focus", StyleBoxEmpty.new())
		rejoin_button.pressed.connect(_on_rejoin_pressed)
		add_child(rejoin_button)
	# Same width and left edge as the create lobby box, right below it.
	var create_box: Control = $"create lobby"
	var box := create_box.get_rect()
	rejoin_button.position = Vector2(box.position.x, box.end.y + 24.0)
	rejoin_button.size = Vector2(box.size.x, 90.0)
	_update_rejoin_text()
	rejoin_button.show()

func _make_box(color: Color) -> StyleBoxFlat:
	var box := StyleBoxFlat.new()
	box.bg_color = color
	box.set_corner_radius_all(16)
	box.shadow_size = 5
	box.shadow_offset = Vector2(0, 3.41)
	return box

## Straight back into the round: the game scene's room.join gets our role back.
func _on_rejoin_pressed() -> void:
	var code := str(rejoin_info.get("code", ""))
	if code == "":
		return
	GameState.lobby_code = code
	GameState.rejoining = true
	# Talk to the partner again (the lobby list hung up the voice chat).
	GameState.voice_join(code)
	if str(rejoin_info.get("role", "")) == "mission_control":
		get_tree().change_scene_to_file(MISSION_CONTROL_SCENE)
	else:
		get_tree().change_scene_to_file(ON_SITE_SCENE)
