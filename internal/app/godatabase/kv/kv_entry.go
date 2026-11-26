package kv

import (
	"encoding/binary"
	"io"
)

type Entry struct {
	key []byte
	val []byte
}

func (ent *Entry) Encode() []byte {
	value := make([]byte, 4+4+len(ent.key)+len(ent.val))
	binary.LittleEndian.PutUint32(value[0:4], uint32(len(ent.key)))
	binary.LittleEndian.PutUint32(value[4:8], uint32(len(ent.val)))
	copy(value[8:], ent.key)
	copy(value[8+len(ent.key):], ent.val)
	return value
}

func (ent *Entry) Decode(r io.Reader) error {
	keyLen := make([]byte, 4)
	valLen := make([]byte, 4)
	if _, err := r.Read(keyLen); err != nil {
		return err
	}
	if _, err := r.Read(valLen); err != nil {
		return err
	}

	ent.key = make([]byte, binary.LittleEndian.Uint32(keyLen))
	ent.val = make([]byte, binary.LittleEndian.Uint32(valLen))
	if _, err := r.Read(ent.key); err != nil {
		return err
	}
	if _, err := r.Read(ent.val); err != nil {
		return err
	}
	return nil
}

// QzBQWVJJOUhU https://trialofcode.org/
