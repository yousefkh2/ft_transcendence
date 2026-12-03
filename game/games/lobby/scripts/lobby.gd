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
