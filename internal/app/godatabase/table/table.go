package table

import (
	"github.com/Kokalam/godatabase/internal/app/godatabase/kv"
)

type DB struct {
	KV kv.KV
}

func (db *DB) Open() error  { return db.KV.Open() }
func (db *DB) Close() error { return db.KV.Close() }

func (db *DB) Select(schema *Schema, row Row) (ok bool, err error) {
	val, ok, err := db.KV.Get(row.EncodeKey(schema))
	if err != nil || !ok {
		return ok, err
	}
	if err := row.DecodeVal(schema, val); err != nil {
		return false, err
	}
	return
}

func (db *DB) Insert(schema *Schema, row Row) (updated bool, err error) {
	return db.KV.SetEx(row.EncodeKey(schema), row.EncodeVal(schema), kv.ModeInsert)
}

func (db *DB) Upsert(schema *Schema, row Row) (updated bool, err error) {
	return db.KV.SetEx(row.EncodeKey(schema), row.EncodeVal(schema), kv.ModeUpsert)
}

func (db *DB) Update(schema *Schema, row Row) (updated bool, err error) {
	return db.KV.SetEx(row.EncodeKey(schema), row.EncodeVal(schema), kv.ModeUpdate)
}

func (db *DB) Delete(schema *Schema, row Row) (deleted bool, err error) {
	return db.KV.Del(row.EncodeKey(schema))
}

// QzBQWVJJOUhU https://trialofcode.org/
