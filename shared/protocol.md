# PixelRealm Binary Protocol Specification

## Overview

All packets use **Little Endian** byte order and follow this structure:

```
[Length: 2 bytes][Type: 1 byte][Payload: N bytes]
```

- **Length**: Total size of Type + Payload (excludes the 2-byte length field)
- **Type**: Packet type identifier
- **Payload**: Variable-length data

## Data Types

| Type | Size | Description |
|------|------|-------------|
| u8 | 1 byte | Unsigned 8-bit integer |
| u16 | 2 bytes | Unsigned 16-bit integer |
| u32 | 4 bytes | Unsigned 32-bit integer |
| i32 | 4 bytes | Signed 32-bit integer |
| f32 | 4 bytes | 32-bit floating point |
| string | 2 + N bytes | Length-prefixed UTF-8 string |
| bytes | 4 + N bytes | Length-prefixed byte array |

---

## Client → Server Packets

### 0x01 - Login
```
[string] username
[string] password
```

### 0x02 - Join World
```
[string] world_name
```

### 0x03 - Leave World
```
(no payload)
```

### 0x04 - Player Input
```
[u8] move_x (-1, 0, 1 encoded as 127, 128, 129)
[u8] move_y (-1, 0, 1 encoded as 127, 128, 129)
[u8] jumping (0 or 1)
[f32] position_x (client-reported for validation)
[f32] position_y
[u32] sequence (for client-side prediction)
```

### 0x05 - Place Block
```
[i32] x (tile coordinate)
[i32] y (tile coordinate)
[u16] block_type_id
[u8] is_background (0 or 1)
```

### 0x06 - Break Block
```
[i32] x (tile coordinate)
[i32] y (tile coordinate)
[u8] is_background (0 or 1)
```

### 0x07 - Chat
```
[string] message
```

### 0x08 - Ping
```
[u32] timestamp (client timestamp in ms)
```

---

## Server → Client Packets

### 0x81 - Login Response
**Success:**
```
[u8] success (1)
[u32] player_id
[string] username
[u32] crystal_shards_high
[u32] crystal_shards_low
```

**Failure:**
```
[u8] success (0)
[u8] error_code
```

### 0x82 - World Data
```
[u32] world_id
[string] world_name
[i32] width
[i32] height
[i32] spawn_x
[i32] spawn_y
[bytes] block_data (gzip compressed)
```

**Block Data Format (decompressed):**
```
[Foreground blocks: width * height * 3 bytes]
[Background blocks: width * height * 3 bytes]

Each block:
[u16] type_id
[u8] damage
```

### 0x83 - Player Joined
```
[u32] player_id
[string] username
[f32] x
[f32] y
```

### 0x84 - Player Left
```
[u32] player_id
```

### 0x85 - Player State
```
[u32] player_id
[f32] x
[f32] y
[f32] velocity_x
[f32] velocity_y
[u32] sequence
```

### 0x86 - Block Update
```
[i32] x
[i32] y
[u16] block_type_id (0 = air/removed)
[u8] is_background
```

### 0x87 - Chat Message
```
[u32] player_id
[string] username
[string] message
```

### 0x88 - Pong
```
[u32] timestamp (echoed from ping)
```

### 0x89 - Error
```
[u8] error_code
[string] message
```

### 0x8A - Inventory Update
```
[u8] slot_index
[u16] block_type_id
[u32] quantity
```

---

## Error Codes

| Code | Name | Description |
|------|------|-------------|
| 0x00 | NONE | No error |
| 0x01 | INVALID_LOGIN | Invalid username/password |
| 0x02 | WORLD_NOT_FOUND | World doesn't exist |
| 0x03 | WORLD_FULL | World at max capacity |
| 0x04 | NO_PERMISSION | Action not allowed |
| 0x05 | INVALID_ACTION | Invalid action |
| 0x06 | RATE_LIMITED | Too many requests |
| 0x07 | INVALID_POSITION | Position validation failed |

---

## Block Types

| ID | Internal Name | Display Name | Solid |
|----|---------------|--------------|-------|
| 0 | air | Udara | No |
| 1 | dirt | Tanah | Yes |
| 2 | stone | Batu | Yes |
| 3 | grass | Rumput | Yes |
| 4 | wood | Kayu | Yes |
| 5 | leaves | Daun | No |
| 6 | sand | Pasir | Yes |
| 7 | water | Air | No |
| 8 | lava | Lava | No |
| 9 | brick | Bata | Yes |
| 10 | glass | Kaca | Yes |
| 11 | iron_ore | Bijih Besi | Yes |
| 12 | gold_ore | Bijih Emas | Yes |
| 13 | crystal_ore | Bijih Kristal | Yes |
| 14 | bedrock | Batuan Dasar | Yes |
| 15 | portal_frame | Bingkai Portal | Yes |
| 16 | essence_altar | Altar Esensi | Yes |
| 17 | storage_chest | Peti Penyimpanan | Yes |
| 18 | torch | Obor | No |
| 19 | crystal_lamp | Lampu Kristal | No |
| 20 | sign | Papan Tanda | No |

---

## Anti-Cheat Validations

Server validates:
1. **Rate Limiting**: Max 30 actions/second per player
2. **Position Validation**: Client position must be within tolerance of server position
3. **Reach Distance**: Block actions limited to 5 tiles from player
4. **Speed Check**: Movement speed cannot exceed max allowed
5. **Inventory Check**: Player must have items to place blocks
6. **Permission Check**: World access level for building
