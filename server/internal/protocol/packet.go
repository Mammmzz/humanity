package protocol

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// Packet types - Client to Server
const (
	PacketLogin         uint8 = 0x01
	PacketJoinWorld     uint8 = 0x02
	PacketLeaveWorld    uint8 = 0x03
	PacketPlayerInput   uint8 = 0x04
	PacketPlaceBlock    uint8 = 0x05
	PacketBreakBlock    uint8 = 0x06
	PacketChat          uint8 = 0x07
	PacketPing          uint8 = 0x08
	PacketRequestWorld  uint8 = 0x09
)

// Packet types - Server to Client
const (
	PacketLoginResponse   uint8 = 0x81
	PacketWorldData       uint8 = 0x82
	PacketPlayerJoined    uint8 = 0x83
	PacketPlayerLeft      uint8 = 0x84
	PacketPlayerState     uint8 = 0x85
	PacketBlockUpdate     uint8 = 0x86
	PacketChatMessage     uint8 = 0x87
	PacketPong            uint8 = 0x88
	PacketError           uint8 = 0x89
	PacketInventoryUpdate uint8 = 0x8A
	PacketWorldList       uint8 = 0x8B
)

// Error codes
const (
	ErrorNone            uint8 = 0x00
	ErrorInvalidLogin    uint8 = 0x01
	ErrorWorldNotFound   uint8 = 0x02
	ErrorWorldFull       uint8 = 0x03
	ErrorNoPermission    uint8 = 0x04
	ErrorInvalidAction   uint8 = 0x05
	ErrorRateLimited     uint8 = 0x06
	ErrorInvalidPosition uint8 = 0x07
)

// Packet represents a binary network packet
type Packet struct {
	Type uint8
	Data []byte
}

// NewPacket creates a new packet with the given type
func NewPacket(packetType uint8) *Packet {
	return &Packet{
		Type: packetType,
		Data: make([]byte, 0),
	}
}

// Encode serializes the packet to bytes
func (p *Packet) Encode() []byte {
	buf := make([]byte, 3+len(p.Data))
	binary.LittleEndian.PutUint16(buf[0:2], uint16(len(p.Data)+1))
	buf[2] = p.Type
	copy(buf[3:], p.Data)
	return buf
}

// Decode deserializes bytes into a packet
func Decode(data []byte) (*Packet, error) {
	if len(data) < 3 {
		return nil, errors.New("packet too short")
	}

	length := binary.LittleEndian.Uint16(data[0:2])
	if int(length) > len(data)-2 {
		return nil, errors.New("incomplete packet")
	}

	return &Packet{
		Type: data[2],
		Data: data[3 : 2+length],
	}, nil
}

// Writer helpers
type PacketWriter struct {
	buf *bytes.Buffer
}

func NewPacketWriter(packetType uint8) *PacketWriter {
	pw := &PacketWriter{buf: new(bytes.Buffer)}
	pw.buf.WriteByte(0) // placeholder for length
	pw.buf.WriteByte(0) // placeholder for length
	pw.buf.WriteByte(packetType)
	return pw
}

func (pw *PacketWriter) WriteUint8(v uint8) {
	pw.buf.WriteByte(v)
}

func (pw *PacketWriter) WriteUint16(v uint16) {
	binary.Write(pw.buf, binary.LittleEndian, v)
}

func (pw *PacketWriter) WriteUint32(v uint32) {
	binary.Write(pw.buf, binary.LittleEndian, v)
}

func (pw *PacketWriter) WriteInt32(v int32) {
	binary.Write(pw.buf, binary.LittleEndian, v)
}

func (pw *PacketWriter) WriteFloat32(v float32) {
	binary.Write(pw.buf, binary.LittleEndian, v)
}

func (pw *PacketWriter) WriteString(s string) {
	pw.WriteUint16(uint16(len(s)))
	pw.buf.WriteString(s)
}

func (pw *PacketWriter) WriteBytes(data []byte) {
	pw.WriteUint32(uint32(len(data)))
	pw.buf.Write(data)
}

func (pw *PacketWriter) Bytes() []byte {
	data := pw.buf.Bytes()
	length := uint16(len(data) - 2)
	binary.LittleEndian.PutUint16(data[0:2], length)
	return data
}

// Reader helpers
type PacketReader struct {
	buf *bytes.Reader
}

func NewPacketReader(data []byte) *PacketReader {
	return &PacketReader{buf: bytes.NewReader(data)}
}

func (pr *PacketReader) ReadUint8() (uint8, error) {
	var v uint8
	err := binary.Read(pr.buf, binary.LittleEndian, &v)
	return v, err
}

func (pr *PacketReader) ReadUint16() (uint16, error) {
	var v uint16
	err := binary.Read(pr.buf, binary.LittleEndian, &v)
	return v, err
}

func (pr *PacketReader) ReadUint32() (uint32, error) {
	var v uint32
	err := binary.Read(pr.buf, binary.LittleEndian, &v)
	return v, err
}

func (pr *PacketReader) ReadInt32() (int32, error) {
	var v int32
	err := binary.Read(pr.buf, binary.LittleEndian, &v)
	return v, err
}

func (pr *PacketReader) ReadFloat32() (float32, error) {
	var v float32
	err := binary.Read(pr.buf, binary.LittleEndian, &v)
	return v, err
}

func (pr *PacketReader) ReadString() (string, error) {
	length, err := pr.ReadUint16()
	if err != nil {
		return "", err
	}
	data := make([]byte, length)
	_, err = pr.buf.Read(data)
	return string(data), err
}

func (pr *PacketReader) ReadBytes() ([]byte, error) {
	length, err := pr.ReadUint32()
	if err != nil {
		return nil, err
	}
	data := make([]byte, length)
	_, err = pr.buf.Read(data)
	return data, err
}
