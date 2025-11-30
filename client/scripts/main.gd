extends Control

# UI References
@onready var login_panel = $LoginPanel
@onready var world_panel = $WorldPanel
@onready var game_ui = $GameUI
@onready var game_world = $GameWorld
@onready var camera = $GameWorld/Camera2D

# Login panel
@onready var username_input = $LoginPanel/VBox/UsernameInput
@onready var password_input = $LoginPanel/VBox/PasswordInput
@onready var login_button = $LoginPanel/VBox/LoginButton
@onready var login_status = $LoginPanel/VBox/StatusLabel

# World panel
@onready var world_input = $WorldPanel/VBox/WorldInput
@onready var enter_button = $WorldPanel/VBox/EnterButton
@onready var world_status = $WorldPanel/VBox/StatusLabel

# Game UI
@onready var world_name_label = $GameUI/TopBar/HBox/WorldName
@onready var crystal_label = $GameUI/TopBar/HBox/CrystalShards
@onready var latency_label = $GameUI/TopBar/HBox/Latency
@onready var chat_log = $GameUI/ChatPanel/VBox/ChatLog
@onready var chat_input = $GameUI/ChatPanel/VBox/ChatInput
@onready var hotbar = $GameUI/Hotbar

# Game objects
var world_node: Node2D
var player_node: CharacterBody2D

# Preloads
var WorldScript = preload("res://scripts/world/world.gd")
var PlayerScript = preload("res://scripts/player/player.gd")

func _ready():
	_connect_signals()
	_connect_to_server()
	_setup_hotbar()

func _connect_signals():
	# Network signals
	Network.connected.connect(_on_connected)
	Network.disconnected.connect(_on_disconnected)
	Network.login_response.connect(_on_login_response)
	Network.world_data_received.connect(_on_world_loaded)
	Network.chat_received.connect(_on_chat_received)
	Network.error_received.connect(_on_error_received)
	
	# UI signals
	login_button.pressed.connect(_on_login_pressed)
	enter_button.pressed.connect(_on_enter_world_pressed)
	chat_input.text_submitted.connect(_on_chat_submitted)
	
	# Input handling
	username_input.text_submitted.connect(func(_t): password_input.grab_focus())
	password_input.text_submitted.connect(func(_t): _on_login_pressed())
	world_input.text_submitted.connect(func(_t): _on_enter_world_pressed())

func _connect_to_server():
	login_status.text = "Connecting..."
	var err = Network.connect_to_server()
	if err != OK:
		login_status.text = "Failed to connect"

func _on_connected():
	login_status.text = "Connected! Enter credentials."
	login_button.disabled = false

func _on_disconnected():
	login_status.text = "Disconnected from server"
	_show_login_panel()

func _on_login_pressed():
	var username = username_input.text.strip_edges()
	var password = password_input.text
	
	if username.length() < 3:
		login_status.text = "Username min 3 characters"
		return
	
	if password.length() < 3:
		login_status.text = "Password min 3 characters"
		return
	
	login_status.text = "Logging in..."
	login_button.disabled = true
	Network.send_login(username, password)

func _on_login_response(success: bool, player_id: int, username: String, crystal_shards: int, error_code: int):
	if success:
		GameState.player_id = player_id
		GameState.username = username
		GameState.crystal_shards = crystal_shards
		GameState.is_logged_in = true
		
		login_status.text = "Login successful!"
		_show_world_panel()
	else:
		login_button.disabled = false
		match error_code:
			Protocol.ERROR_INVALID_LOGIN:
				login_status.text = "Invalid username or password"
			Protocol.ERROR_NO_PERMISSION:
				login_status.text = "Account banned"
			_:
				login_status.text = "Login failed"

func _on_enter_world_pressed():
	var world_name = world_input.text.strip_edges()
	
	if world_name.length() < 1 or world_name.length() > 24:
		world_status.text = "World name 1-24 characters"
		return
	
	world_status.text = "Loading world..."
	enter_button.disabled = true
	Network.send_join_world(world_name)

func _on_world_loaded(world_id: int, name: String, width: int, height: int, spawn_x: int, spawn_y: int, _block_data: PackedByteArray):
	world_status.text = "World loaded!"
	
	# Create world node
	world_node = Node2D.new()
	world_node.set_script(WorldScript)
	game_world.add_child(world_node)
	
	# Create player
	player_node = CharacterBody2D.new()
	player_node.set_script(PlayerScript)
	player_node.position = Vector2(spawn_x * 32, spawn_y * 32)
	game_world.add_child(player_node)
	
	# Link player and world
	world_node.set_local_player(player_node)
	player_node.set_world(world_node)
	
	# Setup camera to follow player
	camera.reparent(player_node)
	camera.position = Vector2.ZERO
	
	# Update UI
	world_name_label.text = "World: " + name
	crystal_label.text = "💎 " + str(GameState.crystal_shards)
	
	_show_game_ui()

func _on_chat_received(player_id: int, username: String, message: String):
	chat_log.append_text("[%s]: %s\n" % [username, message])

func _on_chat_submitted(text: String):
	if text.strip_edges().length() > 0:
		Network.send_chat(text)
	chat_input.clear()

func _on_error_received(error_code: int, message: String):
	world_status.text = "Error: " + message
	enter_button.disabled = false

func _show_login_panel():
	login_panel.visible = true
	world_panel.visible = false
	game_ui.visible = false
	game_world.visible = false

func _show_world_panel():
	login_panel.visible = false
	world_panel.visible = true
	game_ui.visible = false
	game_world.visible = false
	enter_button.disabled = false
	world_input.grab_focus()

func _show_game_ui():
	login_panel.visible = false
	world_panel.visible = false
	game_ui.visible = true
	game_world.visible = true

func _setup_hotbar():
	# Create 10 hotbar slots
	for i in range(10):
		var slot = Panel.new()
		slot.custom_minimum_size = Vector2(40, 40)
		slot.name = "Slot%d" % i
		
		var label = Label.new()
		label.text = str((i + 1) % 10)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		label.anchors_preset = Control.PRESET_FULL_RECT
		slot.add_child(label)
		
		hotbar.add_child(slot)

func _process(_delta):
	if game_ui.visible:
		latency_label.text = "Ping: %dms" % GameState.latency
		
		# Hotbar selection with number keys
		for i in range(10):
			var key = KEY_1 + i
			if i == 9:
				key = KEY_0
			if Input.is_key_pressed(key):
				GameState.selected_slot = i
				_update_hotbar_selection()

func _update_hotbar_selection():
	for i in range(hotbar.get_child_count()):
		var slot = hotbar.get_child(i)
		if i == GameState.selected_slot:
			slot.modulate = Color(1.2, 1.2, 0.8)
		else:
			slot.modulate = Color.WHITE

func _input(event):
	# Toggle chat focus with Enter
	if event is InputEventKey and event.pressed and event.keycode == KEY_ENTER:
		if game_ui.visible and not chat_input.has_focus():
			chat_input.grab_focus()
