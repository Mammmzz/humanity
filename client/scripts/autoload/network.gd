extends Node

# Network autoload - handles WebSocket connection to server

signal connected
signal disconnected
signal login_response(success: bool, player_id: int, username: String, crystal_shards: int, error_code: int)
signal world_data_received(world_id: int, name: String, width: int, height: int, spawn_x: int, spawn_y: int, block_data: PackedByteArray)
signal player_joined(player_id: int, username: String, x: float, y: float)
signal player_left(player_id: int)
signal player_state_updated(player_id: int, x: float, y: float, vel_x: float, vel_y: float, sequence: int)
signal block_updated(x: int, y: int, block_type_id: int, is_background: bool)
signal chat_received(player_id: int, username: String, message: String)
signal error_received(error_code: int, message: String)

const SERVER_URL = "ws://localhost:8080/ws"

var socket: WebSocketPeer
var is_connected: bool = false
var input_sequence: int = 0

func _ready():
	socket = WebSocketPeer.new()

func _process(_delta):
	if socket.get_ready_state() == WebSocketPeer.STATE_CLOSED:
		if is_connected:
			is_connected = false
			disconnected.emit()
		return
	
	socket.poll()
	
	if socket.get_ready_state() == WebSocketPeer.STATE_OPEN:
		if not is_connected:
			is_connected = true
			connected.emit()
		
		while socket.get_available_packet_count() > 0:
			var packet = socket.get_packet()
			_handle_packet(packet)

func connect_to_server() -> Error:
	var err = socket.connect_to_url(SERVER_URL)
	if err != OK:
		push_error("Failed to connect to server: %s" % err)
	return err

func disconnect_from_server():
	socket.close()

func _handle_packet(data: PackedByteArray):
	if data.size() < 3:
		return
	
	var length = data.decode_u16(0)
	var packet_type = data[2]
	var payload = data.slice(3)
	
	match packet_type:
		Protocol.PACKET_LOGIN_RESPONSE:
			_handle_login_response(payload)
		Protocol.PACKET_WORLD_DATA:
			_handle_world_data(payload)
		Protocol.PACKET_PLAYER_JOINED:
			_handle_player_joined(payload)
		Protocol.PACKET_PLAYER_LEFT:
			_handle_player_left(payload)
		Protocol.PACKET_PLAYER_STATE:
			_handle_player_state(payload)
		Protocol.PACKET_BLOCK_UPDATE:
			_handle_block_update(payload)
		Protocol.PACKET_CHAT_MESSAGE:
			_handle_chat_message(payload)
		Protocol.PACKET_ERROR:
			_handle_error(payload)
		Protocol.PACKET_PONG:
			_handle_pong(payload)

func _handle_login_response(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var success = reader.read_u8() == 1
	
	if success:
		var player_id = reader.read_u32()
		var username = reader.read_string()
		var shards_high = reader.read_u32()
		var shards_low = reader.read_u32()
		var crystal_shards = (shards_high << 32) | shards_low
		login_response.emit(true, player_id, username, crystal_shards, 0)
	else:
		var error_code = reader.read_u8()
		login_response.emit(false, 0, "", 0, error_code)

func _handle_world_data(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var world_id = reader.read_u32()
	var name = reader.read_string()
	var width = reader.read_i32()
	var height = reader.read_i32()
	var spawn_x = reader.read_i32()
	var spawn_y = reader.read_i32()
	var block_data = reader.read_bytes()
	world_data_received.emit(world_id, name, width, height, spawn_x, spawn_y, block_data)

func _handle_player_joined(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var player_id = reader.read_u32()
	var username = reader.read_string()
	var x = reader.read_f32()
	var y = reader.read_f32()
	player_joined.emit(player_id, username, x, y)

func _handle_player_left(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var player_id = reader.read_u32()
	player_left.emit(player_id)

func _handle_player_state(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var player_id = reader.read_u32()
	var x = reader.read_f32()
	var y = reader.read_f32()
	var vel_x = reader.read_f32()
	var vel_y = reader.read_f32()
	var sequence = reader.read_u32()
	player_state_updated.emit(player_id, x, y, vel_x, vel_y, sequence)

func _handle_block_update(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var x = reader.read_i32()
	var y = reader.read_i32()
	var block_type_id = reader.read_u16()
	var is_background = reader.read_u8() == 1
	block_updated.emit(x, y, block_type_id, is_background)

func _handle_chat_message(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var player_id = reader.read_u32()
	var username = reader.read_string()
	var message = reader.read_string()
	chat_received.emit(player_id, username, message)

func _handle_error(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var error_code = reader.read_u8()
	var message = reader.read_string()
	error_received.emit(error_code, message)

func _handle_pong(data: PackedByteArray):
	var reader = Protocol.PacketReader.new(data)
	var timestamp = reader.read_u32()
	var latency = Time.get_ticks_msec() - timestamp
	GameState.latency = latency

# ============================================
# SEND FUNCTIONS
# ============================================

func send_login(username: String, password: String):
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_LOGIN)
	writer.write_string(username)
	writer.write_string(password)
	_send(writer.get_data())

func send_join_world(world_name: String):
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_JOIN_WORLD)
	writer.write_string(world_name)
	_send(writer.get_data())

func send_leave_world():
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_LEAVE_WORLD)
	_send(writer.get_data())

func send_player_input(move_x: int, move_y: int, jumping: bool, pos_x: float, pos_y: float):
	input_sequence += 1
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_PLAYER_INPUT)
	writer.write_u8(move_x + 128)  # Convert -1,0,1 to unsigned
	writer.write_u8(move_y + 128)
	writer.write_u8(1 if jumping else 0)
	writer.write_f32(pos_x)
	writer.write_f32(pos_y)
	writer.write_u32(input_sequence)
	_send(writer.get_data())

func send_place_block(x: int, y: int, block_type_id: int, is_background: bool):
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_PLACE_BLOCK)
	writer.write_i32(x)
	writer.write_i32(y)
	writer.write_u16(block_type_id)
	writer.write_u8(1 if is_background else 0)
	_send(writer.get_data())

func send_break_block(x: int, y: int, is_background: bool):
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_BREAK_BLOCK)
	writer.write_i32(x)
	writer.write_i32(y)
	writer.write_u8(1 if is_background else 0)
	_send(writer.get_data())

func send_chat(message: String):
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_CHAT)
	writer.write_string(message)
	_send(writer.get_data())

func send_ping():
	var writer = Protocol.PacketWriter.new(Protocol.PACKET_PING)
	writer.write_u32(Time.get_ticks_msec())
	_send(writer.get_data())

func _send(data: PackedByteArray):
	if is_connected:
		socket.send(data)
