extends OptionButton


func _on_item_selected(index: int) -> void:
	var locale := "ENGLISH"
	match index:
		0:
			locale = "ENGLISH"
		1:
			locale = "GERMAN"
		2:
			locale = "POLISH"
		3:
			locale = "TURKISH"
	GameState.choose_locale(locale)


func _on_ready() -> void:
	_select_current_locale()
	# The profile's learning language can arrive after the menu is shown.
	GameState.locale_changed.connect(_select_current_locale)
	var popup = get_popup()
	popup.add_theme_font_override("font", preload("res://game_files/fonts/GrapeSoda.ttf"))
	popup.add_theme_font_size_override("font_size", 48)


func _select_current_locale() -> void:
	match GameState.selected_locale:
		"GERMAN":
			select(1)
		"POLISH":
			select(2)
		"TURKISH":
			select(3)
		_:
			select(0)
