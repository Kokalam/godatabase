package kv

import "bytes"

type KV struct {
	Path string
	log  Log
	mem  map[string][]byte
}

func (kv *KV) Open() error {
	kv.log.FileName = kv.Path
	kv.mem = map[string][]byte{} // empty
	if err := kv.log.Open(); err != nil {
		return err
	}
	for {
		var entry Entry
		if eof, err := kv.log.Read(&entry); err != nil {
			return err
		} else if eof {
			break
		} else {
			if entry.deleted {
				delete(kv.mem, string(entry.key))
			} else {
				kv.mem[string(entry.key)] = entry.val
			}
		}

	}
	return nil
}

func (kv *KV) Close() error {
	if err := kv.log.Close(); err != nil {
		return err
	}
	return nil
}

func (kv *KV) Get(key []byte) (val []byte, ok bool, err error) {
	val, ok = kv.mem[string(key)]
	return
}

type UpdateMode int

const (
	ModeUpsert UpdateMode = 0 // insert or update
	ModeInsert UpdateMode = 1 // insert new
	ModeUpdate UpdateMode = 2 // update existing
)

func (kv *KV) SetEx(key []byte, val []byte, mode UpdateMode) (updated bool, err error) {
	prev, exists := kv.mem[string(key)]
	switch mode {
	case ModeUpdate:
		updated = exists && !bytes.Equal(prev, val)
	case ModeInsert:
		updated = !exists
	case ModeUpsert:
		updated = !exists || !bytes.Equal(prev, val)
	}
	if updated {
		if err = kv.log.Write(&Entry{key: key, val: val, deleted: false}); err != nil {
			return false, err
		}
		kv.mem[string(key)] = val
	}
	return
}

func (kv *KV) Set(key []byte, val []byte) (updated bool, err error) {
	return kv.SetEx(key, val, ModeUpsert)
}

func (kv *KV) Del(key []byte) (deleted bool, err error) {
	_, deleted = kv.mem[string(key)]
	if deleted {
		if err = kv.log.Write(&Entry{key: key, val: nil, deleted: true}); err != nil {
			return false, err
		}
		delete(kv.mem, string(key))
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
