extends CharacterBody2D

const TILE_SIZE = 32
const SPEED = 160.0
const JUMP_VELOCITY = -400.0
const GRAVITY = 980.0
const MAX_REACH = 5  # Blocks

# Client-side prediction
var pending_inputs: Array = []
var last_server_sequence: int = 0

# Visual
var sprite: ColorRect
var username_label: Label

# World reference
var world: Node2D

# Input state
var input_x: int = 0
var input_y: int = 0
var jumping: bool = false

func _ready():
	_setup_visuals()
	
	# Connect to network signals
	Network.player_state_updated.connect(_on_server_state)

func _setup_visuals():
	# Player body
	sprite = ColorRect.new()
	sprite.size = Vector2(24, 32)
	sprite.position = Vector2(-12, -32)
	sprite.color = Color(0.2, 0.8, 0.3)  # Green for local player
	add_child(sprite)
	
	# Username label
	username_label = Label.new()
	username_label.text = GameState.username
	username_label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	username_label.position = Vector2(-50, -50)
	username_label.size = Vector2(100, 20)
	add_child(username_label)
	
	# Collision shape
	var collision = CollisionShape2D.new()
	var shape = RectangleShape2D.new()
	shape.size = Vector2(24, 32)
	collision.shape = shape
	collision.position = Vector2(0, -16)
	add_child(collision)

func _physics_process(delta):
	# Get input
	input_x = 0
	if Input.is_action_pressed("move_left"):
		input_x = -1
	elif Input.is_action_pressed("move_right"):
		input_x = 1
	
	jumping = Input.is_action_pressed("jump")
	
	# Apply gravity
	if not is_on_floor():
		velocity.y += GRAVITY * delta
	
	# Handle jump
	if jumping and is_on_floor():
		velocity.y = JUMP_VELOCITY
	
	# Horizontal movement
	velocity.x = input_x * SPEED
	
	# Move with collision
	move_and_slide()
	
	# Send input to server
	_send_input()
	
	# Handle block interaction
	_handle_block_interaction()

func _send_input():
	# Send input at ~20Hz
	if Engine.get_physics_frames() % 3 == 0:
		Network.send_player_input(
			input_x,
			0,  # Y input not used for movement
			jumping,
			position.x,
			position.y
		)
		
		# Store for reconciliation
		pending_inputs.append({
			"sequence": Network.input_sequence,
			"input_x": input_x,
			"jumping": jumping,
			"position": position
		})
		
		# Keep only recent inputs
		while pending_inputs.size() > 60:
			pending_inputs.pop_front()

func _on_server_state(player_id: int, x: float, y: float, vel_x: float, vel_y: float, sequence: int):
	if player_id != GameState.player_id:
		return
	
	# Server reconciliation
	last_server_sequence = sequence
	
	# Remove acknowledged inputs
	while pending_inputs.size() > 0 and pending_inputs[0]["sequence"] <= sequence:
		pending_inputs.pop_front()
	
	# Check if we need correction
	var server_pos = Vector2(x, y)
	var deviation = position.distance_to(server_pos)
	
	if deviation > 50:  # Significant deviation, snap to server position
		position = server_pos
		velocity = Vector2(vel_x, vel_y)
	elif deviation > 10:  # Small deviation, interpolate
		position = position.lerp(server_pos, 0.3)

func apply_server_state(x: float, y: float, vel_x: float, vel_y: float, sequence: int):
	_on_server_state(GameState.player_id, x, y, vel_x, vel_y, sequence)

func _handle_block_interaction():
	if not world:
		return
	
	# Get mouse position in world coordinates
	var mouse_pos = get_global_mouse_position()
	var tile_x = int(mouse_pos.x / TILE_SIZE)
	var tile_y = int(mouse_pos.y / TILE_SIZE)
	
	# Check reach distance
	var player_tile_x = int(position.x / TILE_SIZE)
	var player_tile_y = int(position.y / TILE_SIZE)
	
	if abs(tile_x - player_tile_x) > MAX_REACH or abs(tile_y - player_tile_y) > MAX_REACH:
		return
	
	# Left click - break block
	if Input.is_action_just_pressed("ui_select") or Input.is_mouse_button_pressed(MOUSE_BUTTON_LEFT):
		var is_background = Input.is_key_pressed(KEY_SHIFT)
		Network.send_break_block(tile_x, tile_y, is_background)
	
	# Right click - place block
	if Input.is_mouse_button_pressed(MOUSE_BUTTON_RIGHT):
		var selected_block = GameState.get_selected_block_type()
		if selected_block > 0 and GameState.has_item(selected_block):
			var is_background = Input.is_key_pressed(KEY_SHIFT)
			Network.send_place_block(tile_x, tile_y, selected_block, is_background)

func set_world(w: Node2D):
	world = w
