package table

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/Kokalam/godatabase/internal/app/godatabase/kv"
)

type DB struct {
	KV     kv.KV
	tables map[string]Schema
}

func (db *DB) Open() error {
	db.tables = map[string]Schema{}
	return db.KV.Open()
}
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

type SQLResult struct {
	Updated int
	Header  []string
	Values  []Row
}

func (db *DB) ExecStmt(stmt interface{}) (r SQLResult, err error) {
	switch ptr := stmt.(type) {
	case *StmtCreatTable:
		err = db.execCreateTable(ptr)
	case *StmtSelect:
		r.Header = ptr.Cols
		r.Values, err = db.execSelect(ptr)
	case *StmtInsert:
		r.Updated, err = db.execInsert(ptr)
	case *StmtUpdate:
		r.Updated, err = db.execUpdate(ptr)
	case *StmtDelete:
		r.Updated, err = db.execDelete(ptr)
	default:
		panic("unreachable")
	}
	return
}

func (db *DB) execCreateTable(stmt *StmtCreatTable) (err error) {
	schema, ok := db.tables[stmt.Table]
	if !ok {
		_, ok, err := db.KV.Get([]byte("@schema_" + schema.Table))
		if err == nil && ok {
			return errors.New("Table already exists")
		}
		if err != nil {
			return err
		}
		schema := Schema{Table: stmt.Table, Cols: stmt.Cols}
		for _, pkey := range stmt.Pkey {
			index := slices.IndexFunc(schema.Cols, func(c Column) bool { return strings.EqualFold(c.Name, pkey) })
			if index == -1 {
				return errors.New("Private key is not a column")
			}
			schema.PKey = append(schema.PKey, index)
		}
		if marshalledSchema, err := json.Marshal(schema); err == nil {
			db.KV.Set([]byte("@schema_"+schema.Table), marshalledSchema)
			db.tables[schema.Table] = schema
		} else {
			return err
		}
	} else {
		return errors.New("Table already exists")
	}
	return nil
}

func (db *DB) GetSchema(table string) (Schema, error) {
	schema, ok := db.tables[table]
	if !ok {
		val, ok, err := db.KV.Get([]byte("@schema_" + table))
		if err == nil && ok {
			err = json.Unmarshal(val, &schema)
		}
		if err != nil {
			return Schema{}, err
		}
		if !ok {
			return Schema{}, errors.New("table is not found")
		}
		db.tables[table] = schema
	}
	return schema, nil
}

func lookupColumns(schemaCols []Column, stmtCols []string) (indices []int, err error) {
	for _, col := range stmtCols {
		index := slices.IndexFunc(schemaCols, func(c Column) bool { return strings.EqualFold(c.Name, col) })
		if index == -1 {
			err = errors.New("Select column not found in schema")
			return
		}
		indices = append(indices, index)
	}
	return
}

func makePKey(schema *Schema, keys []NamedCell) (Row, error) {
	row := make(Row, len(schema.Cols))
	if len(schema.PKey) != len(keys) {
		return row, errors.New("Number of keys in select does not match pkey")
	}
	for _, pkey := range schema.PKey {
		index := slices.IndexFunc(keys, func(c NamedCell) bool {
			return strings.EqualFold(c.Column, schema.Cols[pkey].Name)
		})
		if index == -1 {
			return row, errors.New("Unkown key name in select")
		}
		if keys[index].Value.Type != schema.Cols[pkey].Type {
			return row, errors.New("Invalid type for key in select")
		}
		row[pkey] = keys[index].Value
		keys = slices.Delete(keys, index, index)
	}
	return row, nil
}

func subsetRow(row Row, indices []int) Row {
	subset := make(Row, len(indices))
	for i, index := range indices {
		subset[i] = row[index]
	}
	return subset
}

func (db *DB) execSelect(stmt *StmtSelect) ([]Row, error) {
	schema, ok := db.tables[stmt.Table]
	if !ok {
		return nil, errors.New("table is not found")
	}
	indices, err := lookupColumns(schema.Cols, stmt.Cols)
	if err != nil {
		return nil, err
	}

	row, err := makePKey(&schema, stmt.Keys)
	if err != nil {
		return nil, err
	}
	if ok, err = db.Select(&schema, row); err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}

	row = subsetRow(row, indices)
	return []Row{row}, nil
}

func (db *DB) execInsert(stmt *StmtInsert) (count int, err error) {
	schema, err := db.GetSchema(stmt.Table)
	if err != nil {
		return
	}
	if len(stmt.Value) != len(schema.Cols) {
		return 0, errors.New("Invalid number of columns")
	}
	row := make(Row, len(schema.Cols))
	for index, col := range stmt.Value {
		if schema.Cols[index].Type != col.Type {
			return 0, errors.New("Invalid column type")
		}
		row[index] = col
	}
	ok, err := db.Insert(&schema, row)
	if err != nil {
		return
	}
	if ok {
		count = 1
	}
	return
}

func (db *DB) execUpdate(stmt *StmtUpdate) (count int, err error) {
	schema, err := db.GetSchema(stmt.Table)
	if err != nil {
		return
	}
	row, err := makePKey(&schema, stmt.Keys)
	if err != nil {
		return
	}
	ok, err := db.Select(&schema, row)
	if err != nil {
		return
	}
	if !ok {
		return 0, nil
	}
	for _, val := range stmt.Value {
		colIndex := slices.IndexFunc(schema.Cols, func(c Column) bool { return strings.EqualFold(c.Name, val.Column) })
		if colIndex == -1 {
			return 0, errors.New("Unkown column to set")
		}
		if schema.Cols[colIndex].Type != val.Value.Type {
			return 0, errors.New("Invalid Type to set")
		}
		row[colIndex] = val.Value
	}
	ok, err = db.Update(&schema, row)
	if err != nil {
		return
	}
	if ok {
		count = 1
	}
	return
}

func (db *DB) execDelete(stmt *StmtDelete) (count int, err error) {
	schema, err := db.GetSchema(stmt.Table)
	if err != nil {
		return
	}
	row, err := makePKey(&schema, stmt.Keys)
	if err != nil {
		return
	}
	ok, err := db.Delete(&schema, row)
	if err != nil {
		return
	}
	if ok {
		count = 1
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
