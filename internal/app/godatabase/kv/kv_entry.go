package kv

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

var ErrBadSum = errors.New("bad checksum")

type Entry struct {
	key     []byte
	val     []byte
	deleted bool
}

func (ent *Entry) Encode() []byte {
	value := make([]byte, 4+4+1+len(ent.key)+len(ent.val))
	binary.LittleEndian.PutUint32(value[0:4], uint32(len(ent.key)))
	binary.LittleEndian.PutUint32(value[4:8], uint32(len(ent.val)))
	if ent.deleted {
		copy(value[8:], []byte{0x01})
	} else {
		copy(value[8:], []byte{0x00})
	}
	copy(value[9:], ent.key)
	copy(value[9+len(ent.key):], ent.val)

	checksum := make([]byte, 4)
	binary.LittleEndian.PutUint32(checksum, crc32.ChecksumIEEE(value))
	return append(checksum, value...)
}

func (ent *Entry) Decode(r io.Reader) error {
	checksum := make([]byte, 4)
	if _, err := io.ReadFull(r, checksum); err != nil {
		return err
	}
	crc := binary.LittleEndian.Uint32(checksum)
	header := make([]byte, 9)
	if _, err := io.ReadFull(r, header); err != nil {
		return err
	}
	keyLen := binary.LittleEndian.Uint32(header[0:4])
	valLen := binary.LittleEndian.Uint32(header[4:8])
	ent.deleted = header[8] == 0x01

	content := make([]byte, keyLen+valLen)
	if _, err := r.Read(content); err != nil {
		return err
	}
	data := append(header, content...)
	if crc32.ChecksumIEEE(data) != crc {
		return ErrBadSum
	}
	ent.key = content[:keyLen]
	if !ent.deleted {
		ent.val = content[keyLen:]
	}
	return nil
}

// QzBQWVJJOUhU https://trialofcode.org/
