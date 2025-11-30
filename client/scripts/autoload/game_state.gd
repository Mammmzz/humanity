extends Node

# GameState autoload - holds global game state

# Player info
var player_id: int = 0
var username: String = ""
var crystal_shards: int = 0
var is_logged_in: bool = false

# World info
var current_world_id: int = 0
var current_world_name: String = ""
var world_width: int = 0
var world_height: int = 0

# Network stats
var latency: int = 0

# Other players
var players: Dictionary = {}  # player_id -> PlayerData

# Inventory
var inventory: Array = []  # Array of {block_type_id, quantity}
var selected_slot: int = 0

# Block registry
var block_types: Dictionary = {}

class PlayerData:
	var id: int
	var username: String
	var x: float
	var y: float
	var vel_x: float
	var vel_y: float
	var node: Node2D

func _ready():
	_init_block_types()
	_init_inventory()

func _init_block_types():
	# Initialize default block types
	block_types = {
		0: {"name": "Udara", "solid": false, "color": Color(0, 0, 0, 0)},
		1: {"name": "Tanah", "solid": true, "color": Color(0.55, 0.35, 0.2)},
		2: {"name": "Batu", "solid": true, "color": Color(0.5, 0.5, 0.5)},
		3: {"name": "Rumput", "solid": true, "color": Color(0.3, 0.7, 0.2)},
		4: {"name": "Kayu", "solid": true, "color": Color(0.6, 0.4, 0.2)},
		5: {"name": "Daun", "solid": false, "color": Color(0.2, 0.6, 0.2, 0.8)},
		6: {"name": "Pasir", "solid": true, "color": Color(0.9, 0.85, 0.6)},
		7: {"name": "Air", "solid": false, "color": Color(0.2, 0.4, 0.8, 0.6)},
		8: {"name": "Lava", "solid": false, "color": Color(1.0, 0.4, 0.1, 0.8)},
		9: {"name": "Bata", "solid": true, "color": Color(0.7, 0.3, 0.2)},
		10: {"name": "Kaca", "solid": true, "color": Color(0.8, 0.9, 1.0, 0.4)},
		11: {"name": "Bijih Besi", "solid": true, "color": Color(0.6, 0.5, 0.45)},
		12: {"name": "Bijih Emas", "solid": true, "color": Color(0.9, 0.8, 0.3)},
		13: {"name": "Bijih Kristal", "solid": true, "color": Color(0.6, 0.3, 0.9)},
		14: {"name": "Batuan Dasar", "solid": true, "color": Color(0.2, 0.2, 0.2)},
		15: {"name": "Bingkai Portal", "solid": true, "color": Color(0.4, 0.1, 0.6)},
		16: {"name": "Altar Esensi", "solid": true, "color": Color(0.3, 0.6, 0.8)},
		17: {"name": "Peti", "solid": true, "color": Color(0.5, 0.35, 0.15)},
		18: {"name": "Obor", "solid": false, "color": Color(1.0, 0.8, 0.3)},
		19: {"name": "Lampu Kristal", "solid": false, "color": Color(0.7, 0.5, 1.0)},
		20: {"name": "Papan Tanda", "solid": false, "color": Color(0.6, 0.5, 0.3)},
	}

func _init_inventory():
	# Initialize empty inventory with 40 slots
	inventory.clear()
	for i in range(40):
		inventory.append({"block_type_id": 0, "quantity": 0})

func reset():
	player_id = 0
	username = ""
	crystal_shards = 0
	is_logged_in = false
	current_world_id = 0
	current_world_name = ""
	players.clear()
	_init_inventory()

func add_player(id: int, name: String, x: float, y: float) -> PlayerData:
	var data = PlayerData.new()
	data.id = id
	data.username = name
	data.x = x
	data.y = y
	players[id] = data
	return data

func remove_player(id: int):
	if players.has(id):
		var data = players[id]
		if data.node:
			data.node.queue_free()
		players.erase(id)

func update_player_position(id: int, x: float, y: float, vel_x: float, vel_y: float):
	if players.has(id):
		var data = players[id]
		data.x = x
		data.y = y
		data.vel_x = vel_x
		data.vel_y = vel_y

func get_block_color(type_id: int) -> Color:
	if block_types.has(type_id):
		return block_types[type_id]["color"]
	return Color.MAGENTA  # Unknown block

func is_block_solid(type_id: int) -> bool:
	if block_types.has(type_id):
		return block_types[type_id]["solid"]
	return false

func get_block_name(type_id: int) -> String:
	if block_types.has(type_id):
		return block_types[type_id]["name"]
	return "Unknown"

func add_to_inventory(block_type_id: int, quantity: int) -> int:
	# Returns remaining quantity that couldn't be added
	var remaining = quantity
	
	# First try to stack
	for slot in inventory:
		if slot["block_type_id"] == block_type_id and slot["quantity"] < 999:
			var can_add = min(remaining, 999 - slot["quantity"])
			slot["quantity"] += can_add
			remaining -= can_add
			if remaining <= 0:
				return 0
	
	# Then find empty slots
	for slot in inventory:
		if slot["quantity"] == 0:
			var can_add = min(remaining, 999)
			slot["block_type_id"] = block_type_id
			slot["quantity"] = can_add
			remaining -= can_add
			if remaining <= 0:
				return 0
	
	return remaining

func remove_from_inventory(block_type_id: int, quantity: int) -> bool:
	# Check if we have enough
	var total = 0
	for slot in inventory:
		if slot["block_type_id"] == block_type_id:
			total += slot["quantity"]
	
	if total < quantity:
		return false
	
	# Remove items
	var remaining = quantity
	for slot in inventory:
		if slot["block_type_id"] == block_type_id:
			var to_remove = min(remaining, slot["quantity"])
			slot["quantity"] -= to_remove
			remaining -= to_remove
			if slot["quantity"] == 0:
				slot["block_type_id"] = 0
			if remaining <= 0:
				break
	
	return true

func get_selected_block_type() -> int:
	if selected_slot >= 0 and selected_slot < inventory.size():
		return inventory[selected_slot]["block_type_id"]
	return 0

func has_item(block_type_id: int, quantity: int = 1) -> bool:
	var total = 0
	for slot in inventory:
		if slot["block_type_id"] == block_type_id:
			total += slot["quantity"]
	return total >= quantity
