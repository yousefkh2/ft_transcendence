extends Node

## Emitted when the player's profile picture has been downloaded (or removed).
signal avatar_changed
## Emitted when the website reports a new voice chat state (see voice_status).
signal voice_status_changed(status: String)
## Emitted when the game language was switched to the player's learning language from their profile.
signal locale_changed

## Backend address outside the browser (Godot editor). In the browser the game uses the website's
## own address instead: nginx (or the Vite dev server) passes /api and /ws on to the backend,
## so it also works when another computer opens the site by IP.
const DEV_API_URL := "http://localhost:8080"
const ROUNDED_CORNERS_SHADER := preload("res://game_files/shaders/rounded_corners.gdshader")
## Corner radius of the profile picture, as a share of its side (0.5 would be a circle).
const AVATAR_CORNER_RADIUS := 0.2
## A player without a picture gets the same placeholder as on the website (frontend BaseAvatar):
## the first letter of the name in white on a purple gradient from the top-left to the bottom-right.
const AVATAR_GRADIENT_FROM := Color("#4648d4")
const AVATAR_GRADIENT_TO := Color("#6063ee")
## Height of the letter as a share of the picture's side (the website uses 28px in a 72px avatar).
const AVATAR_INITIAL_SIZE := 0.45
const AVATAR_INITIAL_NODE := "AvatarInitial"
const GAME_FONT: FontFile = preload("res://game_files/fonts/GrapeSoda.ttf")

var auth_token: String = ""
var lobby_code: String = ""
var lobby_data: Dictionary = {}
var game_mode: String = ""
var status: String = ""
var player_count: int = 0
var player_name: String = ""  
var player_level: int = -1  # -1 until the profile is loaded
var game_lang: String = ""
var selected_locale: String = "ENGLISH"
# True once the player picked a language in the game settings: the profile no longer overrides it.
var locale_chosen_by_player := false
var player_role: int = 0
var lobby_message: String = ""
# Set by the lobby's "Back to your game" button until the game room answers (livingroom_game.gd).
var rejoining := false

# The player's level for the profile box, like "Level 5". Same wording as the website in every language.
# The backend computes the level from the XP (backend/internal/game/level.go).
func level_text() -> String:
	if player_level < 0:
		return tr("_PROFILE_RANK_LOADING_")
	return tr("_PROFILE_LEVEL_").format({"level": player_level})

# Errors go to the Godot editor output while developing, but never to the browser console:
# the website must not show errors or warnings in the console, not even in a debug export.
func log_error(message: String) -> void:
	if OS.has_feature("editor"):
		push_error(message)

# --- Backend address -----------------------------------------------------------

# Sent with every API request, like the website does (frontend/src/api/client.ts): the backend then
# answers client errors (4xx) with 200 + the real code in X-Error-Status, so the browser does not
# print them as red errors in the console (for example a 404 for a wrong lobby code).
const SOFT_ERRORS_HEADER := "X-Soft-Errors: 1"

## The real status code of a response: X-Error-Status when the backend softened a 4xx, else response_code.
func real_status(response_code: int, headers: PackedStringArray) -> int:
	for header in headers:
		if header.to_lower().begins_with("x-error-status:"):
			var code := header.substr(header.find(":") + 1).strip_edges()
			if code.is_valid_int():
				return code.to_int()
	return response_code

var _api_url := ""

## "https://192.168.1.20" in the browser, DEV_API_URL in the editor. No trailing slash.
func api_url() -> String:
	if _api_url == "":
		_api_url = DEV_API_URL
		if OS.has_feature("web"):
			var origin = JavaScriptBridge.eval("window.location.origin", true)
			if typeof(origin) == TYPE_STRING and origin.begins_with("http"):
				_api_url = origin
	return _api_url

## WebSocket address for a path like "/ws/lobby": wss:// on an https page, ws:// otherwise.
func ws_url(path: String) -> String:
	var base := api_url()
	if base.begins_with("https://"):
		return "wss://" + base.substr(8) + path
	return "ws://" + base.trim_prefix("http://") + path

# --- Profile picture ----------------------------------------------------------

# The picture the website shows for this player; null when they have none (the scene keeps its placeholder).
var avatar_texture: Texture2D
# The avatarUrl from the profile. It changes whenever the player uploads a new picture.
var _avatar_url := ""
var _avatar_request: HTTPRequest

## Called with the avatarUrl from /api/users/me ("" when the player has no picture).
func set_avatar_url(url: String) -> void:
	if url == _avatar_url:
		return
	_avatar_url = url
	_avatar_request.cancel_request()
	if url == "":
		avatar_texture = null
		avatar_changed.emit()
		return
	# The picture endpoint is public, so no token is needed.
	if _avatar_request.request(api_url() + url, [SOFT_ERRORS_HEADER]) != OK:
		_avatar_failed("Profile picture request failed to send.")

## Like the website when a picture fails to load: log it and show the letter placeholder.
func _avatar_failed(message: String) -> void:
	log_error(message)
	_avatar_url = ""
	avatar_texture = null
	avatar_changed.emit()

func _on_avatar_completed(result: int, response_code: int, headers: PackedStringArray, body: PackedByteArray) -> void:
	response_code = real_status(response_code, headers)
	if result != HTTPRequest.RESULT_SUCCESS or response_code != 200 or body.size() < 4:
		_avatar_failed("Could not download the profile picture (%d)." % response_code)
		return

	# The backend stores pictures as PNG or JPEG; tell them apart by their first bytes.
	var image := Image.new()
	var error := ERR_FILE_UNRECOGNIZED
	if body[0] == 0x89 and body[1] == 0x50:
		error = image.load_png_from_buffer(body)
	elif body[0] == 0xFF and body[1] == 0xD8:
		error = image.load_jpg_from_buffer(body)
	if error != OK:
		_avatar_failed("Could not read the profile picture.")
		return

	# Crop to the centred square so the rounded corners sit on the picture's real corners.
	var side := mini(image.get_width(), image.get_height())
	if image.get_width() != image.get_height():
		image = image.get_region(Rect2i((image.get_width() - side) / 2, (image.get_height() - side) / 2, side, side))

	avatar_texture = ImageTexture.create_from_image(image)
	avatar_changed.emit()

## Puts the player's picture into a profile box as a rounded square, centred in the box.
## Without a picture it shows the website's placeholder: the first letter of the name on a gradient.
## Call it again when the name changes, so the letter follows.
func apply_avatar(rect: TextureRect) -> void:
	rect.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	# Centred (not covered) so the whole square is drawn and the shader's UVs span the picture.
	rect.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	rect.texture = avatar_texture if avatar_texture != null else _avatar_placeholder_texture()
	var rounded := ShaderMaterial.new()
	rounded.shader = ROUNDED_CORNERS_SHADER
	rounded.set_shader_parameter("radius", AVATAR_CORNER_RADIUS)
	rect.material = rounded
	_update_avatar_initial(rect)

var _avatar_placeholder: GradientTexture2D

# The square gradient behind the letter. Made once and shared by every profile box.
func _avatar_placeholder_texture() -> GradientTexture2D:
	if _avatar_placeholder == null:
		var gradient := Gradient.new()
		gradient.set_color(0, AVATAR_GRADIENT_FROM)
		gradient.set_color(1, AVATAR_GRADIENT_TO)
		_avatar_placeholder = GradientTexture2D.new()
		_avatar_placeholder.gradient = gradient
		_avatar_placeholder.fill = GradientTexture2D.FILL_LINEAR
		_avatar_placeholder.fill_from = Vector2(0, 0)
		_avatar_placeholder.fill_to = Vector2(1, 1)
		_avatar_placeholder.width = 128
		_avatar_placeholder.height = 128
	return _avatar_placeholder

# Adds, updates or removes the letter drawn over the placeholder.
func _update_avatar_initial(rect: TextureRect) -> void:
	var label := rect.get_node_or_null(AVATAR_INITIAL_NODE) as Label
	if avatar_texture != null:
		if label != null:
			rect.remove_child(label)
			label.queue_free()
		return
	if label == null:
		label = Label.new()
		label.name = AVATAR_INITIAL_NODE
		label.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		label.mouse_filter = Control.MOUSE_FILTER_IGNORE
		label.add_theme_font_override("font", GAME_FONT)
		label.add_theme_color_override("font_color", Color.WHITE)
		rect.add_child(label)
		# The letter grows with the box; the label fills the box, so it resizes with it.
		label.resized.connect(func() -> void: _fit_avatar_initial(label))
	label.text = player_name.substr(0, 1).to_upper() if player_name != "" else "?"
	_fit_avatar_initial(label)

func _fit_avatar_initial(label: Label) -> void:
	# The picture is the largest square in the box, so the letter is sized from the shorter side.
	var side := minf(label.size.x, label.size.y)
	if side > 0:
		label.add_theme_font_size_override("font_size", maxi(1, int(side * AVATAR_INITIAL_SIZE)))

# --- Voice chat ----------------------------------------------------------------
# The voice chat runs on the website around the game (frontend/src/composables/useVoiceChat.ts):
# a web export of Godot cannot send microphone audio. The game only tells the website which lobby
# the player is in and shows the state it reports back.

## "off", "requesting-mic", "mic-denied", "waiting", "connected" or "error".
## "unavailable" when the game does not run inside the website (e.g. in the Godot editor).
var voice_status := "off"
var voice_muted := false
var _voice_js_cb: JavaScriptObject

## Join the voice chat of a lobby (asks for the microphone the first time).
func voice_join(code: String) -> void:
	_post_to_website({"type": "lingodash:voice-join", "roomCode": code})

## Leave the voice chat (back in the lobby list).
func voice_leave() -> void:
	_post_to_website({"type": "lingodash:voice-leave"})

func voice_connected() -> bool:
	return voice_status == "connected"

func _post_to_website(message: Dictionary) -> void:
	if not OS.has_feature("web"):
		return
	var window = JavaScriptBridge.get_interface("window")
	if window != null and window.parent != null:
		window.parent.postMessage(JSON.stringify(message), window.location.origin)

func _listen_to_website() -> void:
	if not OS.has_feature("web"):
		voice_status = "unavailable"
		return
	_voice_js_cb = JavaScriptBridge.create_callback(_on_website_message)
	JavaScriptBridge.get_interface("window").addEventListener("message", _voice_js_cb)

func _on_website_message(args: Array) -> void:
	if args.is_empty():
		return
	var event = args[0]
	# Only accept messages from our own website.
	if str(event.origin) != str(JavaScriptBridge.get_interface("window").location.origin):
		return
	if typeof(event.data) != TYPE_STRING:
		return
	var data = JSON.parse_string(event.data)
	if typeof(data) != TYPE_DICTIONARY:
		return
	match data.get("type", ""):
		"lingodash:voice-status":
			_on_voice_status_message(data)
		"lingodash:auth":
			_on_auth_message(data)

func _on_voice_status_message(data: Dictionary) -> void:
	voice_muted = bool(data.get("muted", false))
	var status := str(data.get("status", "off"))
	if status != voice_status:
		voice_status = status
		voice_status_changed.emit(status)

# --- Game language -------------------------------------------------------------
# The game starts in the language the player is learning (set on the website at sign-up or in the
# profile), until they pick another one in the game settings.

## Learning language codes (backend users.learning_lang) to the game's translation locales.
const LEARNING_LANG_LOCALES := {"en": "ENGLISH", "de": "GERMAN", "pl": "POLISH", "tr": "TURKISH"}

var _profile_request: HTTPRequest
var _profile_requested := false

## Called with the learningLanguage from /api/users/me.
func apply_learning_language(code) -> void:
	if locale_chosen_by_player or typeof(code) != TYPE_STRING:
		return
	var locale: String = LEARNING_LANG_LOCALES.get(code, "")
	if locale == "" or locale == selected_locale:
		return
	selected_locale = locale
	TranslationServer.set_locale(locale)
	locale_changed.emit()

## Called by the player picking a language in the game settings.
func choose_locale(locale: String) -> void:
	locale_chosen_by_player = true
	selected_locale = locale
	TranslationServer.set_locale(locale)

# Right at start-up ask the website for the session token, so the profile (and with it the
# learning language) is known before the player reaches the lobby.
func _request_profile_language() -> void:
	if _profile_requested:
		return
	_profile_requested = true
	_post_to_website({"type": "lingodash:auth-request"})

func _on_auth_message(data: Dictionary) -> void:
	var token = data.get("token")
	if typeof(token) != TYPE_STRING or token == "":
		return
	if auth_token == "":
		auth_token = token
	if _profile_request.get_http_client_status() != HTTPClient.STATUS_DISCONNECTED:
		return
	var headers = ["Authorization: Bearer " + token, SOFT_ERRORS_HEADER]
	if _profile_request.request(api_url() + "/api/users/me", headers, HTTPClient.METHOD_GET) != OK:
		log_error("Profile request for the game language failed to send.")

func _on_profile_completed(result: int, response_code: int, headers: PackedStringArray, body: PackedByteArray) -> void:
	response_code = real_status(response_code, headers)
	if result != HTTPRequest.RESULT_SUCCESS or response_code != 200:
		log_error("Could not load the profile for the game language (%d)." % response_code)
		return
	var response = JSON.parse_string(body.get_string_from_utf8())
	if typeof(response) == TYPE_DICTIONARY:
		apply_learning_language(response.get("learningLanguage"))

# Called when the node enters the scene tree for the first time.
func _ready() -> void:
	_avatar_request = HTTPRequest.new()
	add_child(_avatar_request)
	_avatar_request.request_completed.connect(_on_avatar_completed)
	_profile_request = HTTPRequest.new()
	add_child(_profile_request)
	_profile_request.request_completed.connect(_on_profile_completed)
	_listen_to_website()
	if OS.has_feature("web"):
		_request_profile_language()


# Called every frame. 'delta' is the elapsed time since the previous frame.
func _process(delta: float) -> void:
	pass
