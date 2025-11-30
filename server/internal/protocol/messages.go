package protocol

// ============================================
// CLIENT -> SERVER MESSAGES
// ============================================

// LoginRequest - Client login attempt
type LoginRequest struct {
	Username string
	Password string
}

func (m *LoginRequest) Decode(pr *PacketReader) error {
	var err error
	m.Username, err = pr.ReadString()
	if err != nil {
		return err
	}
	m.Password, err = pr.ReadString()
	return err
}

// JoinWorldRequest - Request to join a world
type JoinWorldRequest struct {
	WorldName string
}

func (m *JoinWorldRequest) Decode(pr *PacketReader) error {
	var err error
	m.WorldName, err = pr.ReadString()
	return err
}

// PlayerInputMessage - Player movement input
type PlayerInputMessage struct {
	MoveX     int8    // -1, 0, 1
	MoveY     int8    // -1, 0, 1 (for jump)
	Jumping   bool
	PositionX float32 // Client-reported position (for validation)
	PositionY float32
	Sequence  uint32  // For client-side prediction reconciliation
}

func (m *PlayerInputMessage) Decode(pr *PacketReader) error {
	moveX, err := pr.ReadUint8()
	if err != nil {
		return err
	}
	m.MoveX = int8(moveX)

	moveY, err := pr.ReadUint8()
	if err != nil {
		return err
	}
	m.MoveY = int8(moveY)

	jumping, err := pr.ReadUint8()
	if err != nil {
		return err
	}
	m.Jumping = jumping == 1

	m.PositionX, err = pr.ReadFloat32()
	if err != nil {
		return err
	}
	m.PositionY, err = pr.ReadFloat32()
	if err != nil {
		return err
	}
	m.Sequence, err = pr.ReadUint32()
	return err
}

// PlaceBlockMessage - Request to place a block
type PlaceBlockMessage struct {
	X           int32
	Y           int32
	BlockTypeID uint16
	IsBackground bool
}

func (m *PlaceBlockMessage) Decode(pr *PacketReader) error {
	var err error
	m.X, err = pr.ReadInt32()
	if err != nil {
		return err
	}
	m.Y, err = pr.ReadInt32()
	if err != nil {
		return err
	}
	m.BlockTypeID, err = pr.ReadUint16()
	if err != nil {
		return err
	}
	bg, err := pr.ReadUint8()
	m.IsBackground = bg == 1
	return err
}

// BreakBlockMessage - Request to break a block
type BreakBlockMessage struct {
	X           int32
	Y           int32
	IsBackground bool
}

func (m *BreakBlockMessage) Decode(pr *PacketReader) error {
	var err error
	m.X, err = pr.ReadInt32()
	if err != nil {
		return err
	}
	m.Y, err = pr.ReadInt32()
	if err != nil {
		return err
	}
	bg, err := pr.ReadUint8()
	m.IsBackground = bg == 1
	return err
}

// ChatMessage - Chat message from client
type ChatMessage struct {
	Message string
}

func (m *ChatMessage) Decode(pr *PacketReader) error {
	var err error
	m.Message, err = pr.ReadString()
	return err
}

// ============================================
// SERVER -> CLIENT MESSAGES
// ============================================

// LoginResponse - Server response to login
func EncodeLoginResponse(success bool, playerID uint32, username string, crystalShards uint64, errorCode uint8) []byte {
	pw := NewPacketWriter(PacketLoginResponse)
	if success {
		pw.WriteUint8(1)
		pw.WriteUint32(playerID)
		pw.WriteString(username)
		pw.WriteUint32(uint32(crystalShards >> 32))
		pw.WriteUint32(uint32(crystalShards))
	} else {
		pw.WriteUint8(0)
		pw.WriteUint8(errorCode)
	}
	return pw.Bytes()
}

// WorldData - Full world data sent to client
func EncodeWorldData(worldID uint32, name string, width, height int32, spawnX, spawnY int32, blockData []byte) []byte {
	pw := NewPacketWriter(PacketWorldData)
	pw.WriteUint32(worldID)
	pw.WriteString(name)
	pw.WriteInt32(width)
	pw.WriteInt32(height)
	pw.WriteInt32(spawnX)
	pw.WriteInt32(spawnY)
	pw.WriteBytes(blockData)
	return pw.Bytes()
}

// PlayerJoined - Notify clients that a player joined
func EncodePlayerJoined(playerID uint32, username string, x, y float32) []byte {
	pw := NewPacketWriter(PacketPlayerJoined)
	pw.WriteUint32(playerID)
	pw.WriteString(username)
	pw.WriteFloat32(x)
	pw.WriteFloat32(y)
	return pw.Bytes()
}

// PlayerLeft - Notify clients that a player left
func EncodePlayerLeft(playerID uint32) []byte {
	pw := NewPacketWriter(PacketPlayerLeft)
	pw.WriteUint32(playerID)
	return pw.Bytes()
}

// PlayerState - Authoritative player position update
func EncodePlayerState(playerID uint32, x, y, velX, velY float32, sequence uint32) []byte {
	pw := NewPacketWriter(PacketPlayerState)
	pw.WriteUint32(playerID)
	pw.WriteFloat32(x)
	pw.WriteFloat32(y)
	pw.WriteFloat32(velX)
	pw.WriteFloat32(velY)
	pw.WriteUint32(sequence)
	return pw.Bytes()
}

// BlockUpdate - Single block change
func EncodeBlockUpdate(x, y int32, blockTypeID uint16, isBackground bool) []byte {
	pw := NewPacketWriter(PacketBlockUpdate)
	pw.WriteInt32(x)
	pw.WriteInt32(y)
	pw.WriteUint16(blockTypeID)
	if isBackground {
		pw.WriteUint8(1)
	} else {
		pw.WriteUint8(0)
	}
	return pw.Bytes()
}

// ServerChatMessage - Chat message from server
func EncodeChatMessage(playerID uint32, username, message string) []byte {
	pw := NewPacketWriter(PacketChatMessage)
	pw.WriteUint32(playerID)
	pw.WriteString(username)
	pw.WriteString(message)
	return pw.Bytes()
}

// Pong - Response to ping
func EncodePong(timestamp uint32) []byte {
	pw := NewPacketWriter(PacketPong)
	pw.WriteUint32(timestamp)
	return pw.Bytes()
}

// Error - Error message
func EncodeError(errorCode uint8, message string) []byte {
	pw := NewPacketWriter(PacketError)
	pw.WriteUint8(errorCode)
	pw.WriteString(message)
	return pw.Bytes()
}

// InventoryUpdate - Update player inventory
func EncodeInventoryUpdate(slot uint8, blockTypeID uint16, quantity uint32) []byte {
	pw := NewPacketWriter(PacketInventoryUpdate)
	pw.WriteUint8(slot)
	pw.WriteUint16(blockTypeID)
	pw.WriteUint32(quantity)
	return pw.Bytes()
}
