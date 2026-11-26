package kv

import "bytes"

type KV struct {
	log Log
	mem map[string][]byte
}

func (kv *KV) Open() error {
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

func (kv *KV) Set(key []byte, val []byte) (updated bool, err error) {
	prev, exists := kv.mem[string(key)]
	kv.mem[string(key)] = val
	updated = !exists || !bytes.Equal(prev, val)
	if updated {
		err = kv.log.Write(&Entry{key: key, val: val, deleted: false})
	}
	return
}

func (kv *KV) Del(key []byte) (deleted bool, err error) {
	_, deleted = kv.mem[string(key)]
	delete(kv.mem, string(key))
	if deleted {
		err = kv.log.Write(&Entry{key: key, val: nil, deleted: true})
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
