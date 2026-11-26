package kv

import (
	"bytes"
	"encoding/binary"
	"io"
)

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
	return value
}

func (ent *Entry) Decode(r io.Reader) error {
	keyLen := make([]byte, 4)
	valLen := make([]byte, 4)
	deleted := make([]byte, 1)
	if _, err := r.Read(keyLen); err != nil {
		return err
	}
	if _, err := r.Read(valLen); err != nil {
		return err
	}
	if _, err := r.Read(deleted); err != nil {
		return err
	}
	ent.deleted = bytes.Equal(deleted, []byte{0x01})

	ent.key = make([]byte, binary.LittleEndian.Uint32(keyLen))
	if _, err := r.Read(ent.key); err != nil {
		return err
	}
	if !ent.deleted {
		ent.val = make([]byte, binary.LittleEndian.Uint32(valLen))
		if _, err := r.Read(ent.val); err != nil {
			return err
		}
	}
	return nil
}

// QzBQWVJJOUhU https://trialofcode.org/
