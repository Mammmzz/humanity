extends Node

# Protocol constants and helpers

# Client -> Server packet types
const PACKET_LOGIN = 0x01
const PACKET_JOIN_WORLD = 0x02
const PACKET_LEAVE_WORLD = 0x03
const PACKET_PLAYER_INPUT = 0x04
const PACKET_PLACE_BLOCK = 0x05
const PACKET_BREAK_BLOCK = 0x06
const PACKET_CHAT = 0x07
const PACKET_PING = 0x08

# Server -> Client packet types
const PACKET_LOGIN_RESPONSE = 0x81
const PACKET_WORLD_DATA = 0x82
const PACKET_PLAYER_JOINED = 0x83
const PACKET_PLAYER_LEFT = 0x84
const PACKET_PLAYER_STATE = 0x85
const PACKET_BLOCK_UPDATE = 0x86
const PACKET_CHAT_MESSAGE = 0x87
const PACKET_PONG = 0x88
const PACKET_ERROR = 0x89
const PACKET_INVENTORY_UPDATE = 0x8A

# Error codes
const ERROR_NONE = 0x00
const ERROR_INVALID_LOGIN = 0x01
const ERROR_WORLD_NOT_FOUND = 0x02
const ERROR_WORLD_FULL = 0x03
const ERROR_NO_PERMISSION = 0x04
const ERROR_INVALID_ACTION = 0x05
const ERROR_RATE_LIMITED = 0x06

class PacketWriter:
	var buffer: PackedByteArray
	
	func _init(packet_type: int):
		buffer = PackedByteArray()
		buffer.resize(3)
		buffer[2] = packet_type
	
	func write_u8(value: int):
		buffer.append(value & 0xFF)
	
	func write_u16(value: int):
		buffer.append(value & 0xFF)
		buffer.append((value >> 8) & 0xFF)
	
	func write_u32(value: int):
		buffer.append(value & 0xFF)
		buffer.append((value >> 8) & 0xFF)
		buffer.append((value >> 16) & 0xFF)
		buffer.append((value >> 24) & 0xFF)
	
	func write_i32(value: int):
		write_u32(value)
	
	func write_f32(value: float):
		var bytes = PackedByteArray()
		bytes.resize(4)
		bytes.encode_float(0, value)
		buffer.append_array(bytes)
	
	func write_string(value: String):
		var utf8 = value.to_utf8_buffer()
		write_u16(utf8.size())
		buffer.append_array(utf8)
	
	func write_bytes(value: PackedByteArray):
		write_u32(value.size())
		buffer.append_array(value)
	
	func get_data() -> PackedByteArray:
		# Set length (excluding the 2-byte length field itself)
		var length = buffer.size() - 2
		buffer[0] = length & 0xFF
		buffer[1] = (length >> 8) & 0xFF
		return buffer

class PacketReader:
	var buffer: PackedByteArray
	var offset: int = 0
	
	func _init(data: PackedByteArray):
		buffer = data
		offset = 0
	
	func read_u8() -> int:
		if offset >= buffer.size():
			return 0
		var value = buffer[offset]
		offset += 1
		return value
	
	func read_u16() -> int:
		if offset + 1 >= buffer.size():
			return 0
		var value = buffer[offset] | (buffer[offset + 1] << 8)
		offset += 2
		return value
	
	func read_u32() -> int:
		if offset + 3 >= buffer.size():
			return 0
		var value = buffer[offset] | (buffer[offset + 1] << 8) | (buffer[offset + 2] << 16) | (buffer[offset + 3] << 24)
		offset += 4
		return value
	
	func read_i32() -> int:
		var value = read_u32()
		if value >= 0x80000000:
			value -= 0x100000000
		return value
	
	func read_f32() -> float:
		if offset + 3 >= buffer.size():
			return 0.0
		var value = buffer.decode_float(offset)
		offset += 4
		return value
	
	func read_string() -> String:
		var length = read_u16()
		if offset + length > buffer.size():
			return ""
		var utf8 = buffer.slice(offset, offset + length)
		offset += length
		return utf8.get_string_from_utf8()
	
	func read_bytes() -> PackedByteArray:
		var length = read_u32()
		if offset + length > buffer.size():
			return PackedByteArray()
		var data = buffer.slice(offset, offset + length)
		offset += length
		return data
