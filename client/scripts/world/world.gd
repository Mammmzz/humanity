extends Node2D

const TILE_SIZE = 32

var world_id: int = 0
var world_name: String = ""
var width: int = 100
var height: int = 60
var spawn_x: int = 50
var spawn_y: int = 30

# Block data: [y][x] = block_type_id
var foreground: Array = []
var background: Array = []

# Visual representation
var foreground_tilemap: TileMapLayer
var background_tilemap: TileMapLayer

# Player reference
var local_player: Node2D
var other_players: Dictionary = {}

func _ready():
	_setup_tilemaps()
	_connect_signals()

func _setup_tilemaps():
	# Create background tilemap
	background_tilemap = TileMapLayer.new()
	background_tilemap.name = "BackgroundTilemap"
	background_tilemap.z_index = -1
	background_tilemap.modulate = Color(0.6, 0.6, 0.6)  # Darker for background
	add_child(background_tilemap)
	
	# Create foreground tilemap
	foreground_tilemap = TileMapLayer.new()
	foreground_tilemap.name = "ForegroundTilemap"
	foreground_tilemap.z_index = 0
	add_child(foreground_tilemap)

func _connect_signals():
	Network.world_data_received.connect(_on_world_data_received)
	Network.player_joined.connect(_on_player_joined)
	Network.player_left.connect(_on_player_left)
	Network.player_state_updated.connect(_on_player_state_updated)
	Network.block_updated.connect(_on_block_updated)

func _on_world_data_received(w_id: int, w_name: String, w: int, h: int, sx: int, sy: int, block_data: PackedByteArray):
	world_id = w_id
	world_name = w_name
	width = w
	height = h
	spawn_x = sx
	spawn_y = sy
	
	GameState.current_world_id = w_id
	GameState.current_world_name = w_name
	GameState.world_width = w
	GameState.world_height = h
	
	_decompress_and_load(block_data)
	_render_world()
	
	# Spawn local player
	if local_player:
		local_player.position = Vector2(spawn_x * TILE_SIZE, spawn_y * TILE_SIZE)

func _decompress_and_load(compressed_data: PackedByteArray):
	# Decompress gzip data
	var decompressed = compressed_data.decompress_dynamic(-1, FileAccess.COMPRESSION_GZIP)
	if decompressed.size() == 0:
		push_error("Failed to decompress world data")
		return
	
	# Initialize arrays
	foreground.clear()
	background.clear()
	for y in range(height):
		foreground.append([])
		background.append([])
		for x in range(width):
			foreground[y].append(0)
			background[y].append(0)
	
	# Parse block data
	# Format: [foreground blocks][background blocks]
	# Each block: 2 bytes (TypeID) + 1 byte (Damage)
	var idx = 0
	
	# Foreground
	for y in range(height):
		for x in range(width):
			if idx + 2 < decompressed.size():
				var type_id = decompressed[idx] | (decompressed[idx + 1] << 8)
				foreground[y][x] = type_id
				idx += 3
	
	# Background
	for y in range(height):
		for x in range(width):
			if idx + 2 < decompressed.size():
				var type_id = decompressed[idx] | (decompressed[idx + 1] << 8)
				background[y][x] = type_id
				idx += 3
	
	print("World loaded: %s (%dx%d)" % [world_name, width, height])

func _render_world():
	# Clear existing tiles
	foreground_tilemap.clear()
	background_tilemap.clear()
	
	# For now, we'll draw colored rectangles
	# In production, you'd use a proper TileSet
	queue_redraw()

func _draw():
	# Draw background blocks
	for y in range(height):
		for x in range(width):
			var type_id = background[y][x] if y < background.size() and x < background[y].size() else 0
			if type_id > 0:
				var color = GameState.get_block_color(type_id)
				color = color.darkened(0.3)  # Darken background
				draw_rect(Rect2(x * TILE_SIZE, y * TILE_SIZE, TILE_SIZE, TILE_SIZE), color)
	
	# Draw foreground blocks
	for y in range(height):
		for x in range(width):
			var type_id = foreground[y][x] if y < foreground.size() and x < foreground[y].size() else 0
			if type_id > 0:
				var color = GameState.get_block_color(type_id)
				draw_rect(Rect2(x * TILE_SIZE, y * TILE_SIZE, TILE_SIZE, TILE_SIZE), color)
				# Draw border
				draw_rect(Rect2(x * TILE_SIZE, y * TILE_SIZE, TILE_SIZE, TILE_SIZE), color.darkened(0.2), false, 1.0)

func _on_player_joined(player_id: int, username: String, x: float, y: float):
	if player_id == GameState.player_id:
		return  # Skip local player
	
	var player_data = GameState.add_player(player_id, username, x, y)
	
	# Create visual representation
	var player_node = _create_player_sprite(username)
	player_node.position = Vector2(x, y)
	add_child(player_node)
	player_data.node = player_node
	other_players[player_id] = player_node
	
	print("Player joined: %s" % username)

func _on_player_left(player_id: int):
	if other_players.has(player_id):
		other_players[player_id].queue_free()
		other_players.erase(player_id)
	GameState.remove_player(player_id)
	print("Player left: %d" % player_id)

func _on_player_state_updated(player_id: int, x: float, y: float, vel_x: float, vel_y: float, sequence: int):
	if player_id == GameState.player_id:
		# Server correction for local player
		if local_player and local_player.has_method("apply_server_state"):
			local_player.apply_server_state(x, y, vel_x, vel_y, sequence)
	else:
		# Update other player position
		GameState.update_player_position(player_id, x, y, vel_x, vel_y)
		if other_players.has(player_id):
			# Smooth interpolation
			var tween = create_tween()
			tween.tween_property(other_players[player_id], "position", Vector2(x, y), 0.05)

func _on_block_updated(x: int, y: int, block_type_id: int, is_background: bool):
	if x < 0 or x >= width or y < 0 or y >= height:
		return
	
	if is_background:
		background[y][x] = block_type_id
	else:
		foreground[y][x] = block_type_id
	
	queue_redraw()

func _create_player_sprite(username: String) -> Node2D:
	var container = Node2D.new()
	
	# Player body
	var sprite = ColorRect.new()
	sprite.size = Vector2(24, 32)
	sprite.position = Vector2(-12, -32)
	sprite.color = Color(0.2, 0.6, 1.0)
	container.add_child(sprite)
	
	# Username label
	var label = Label.new()
	label.text = username
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.position = Vector2(-50, -50)
	label.size = Vector2(100, 20)
	container.add_child(label)
	
	return container

func get_block_at(x: int, y: int, is_background: bool = false) -> int:
	if x < 0 or x >= width or y < 0 or y >= height:
		return 0
	if is_background:
		return background[y][x] if y < background.size() and x < background[y].size() else 0
	return foreground[y][x] if y < foreground.size() and x < foreground[y].size() else 0

func is_solid_at(x: int, y: int) -> bool:
	var type_id = get_block_at(x, y)
	return GameState.is_block_solid(type_id)

func set_local_player(player: Node2D):
	local_player = player
