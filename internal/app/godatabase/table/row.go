package table

import "slices"

type Schema struct {
	Table string
	Cols  []Column
	PKey  []int // indexes of primary key columns
}

type Column struct {
	Name string
	Type CellType
}

type Row []Cell

func (schema *Schema) NewRow() Row {
	return make(Row, len(schema.Cols))
}

func (row Row) EncodeKey(schema *Schema) (key []byte) {
	key = append([]byte(schema.Table), 0x00)
	for _, k := range schema.PKey {
		key = row[k].Encode(key)
	}
	return
}

func (row Row) EncodeVal(schema *Schema) (val []byte) {
	for i, cell := range row {
		if !slices.Contains(schema.PKey, i) {
			val = cell.Encode(val)
		}
	}
	return
}

func (row Row) DecodeKey(schema *Schema, key []byte) (err error) {
	rest := key[len(schema.Table)+1:]
	for _, k := range schema.PKey {
		col := schema.Cols[k]
		row[k] = Cell{Type: col.Type}
		if rest, err = row[k].Decode(rest); err != nil {
			break
		}
	}
	return
}

func (row Row) DecodeVal(schema *Schema, val []byte) (err error) {
	for i, col := range schema.Cols {
		if !slices.Contains(schema.PKey, i) {
			row[i] = Cell{Type: col.Type}
			if val, err = row[i].Decode(val); err != nil {
				break
			}
		}
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
