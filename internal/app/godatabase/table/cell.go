package table

import "encoding/binary"

type CellType uint8

const (
	TypeI64 CellType = 1
	TypeStr CellType = 2
)

type Cell struct {
	Type CellType
	I64  int64
	Str  []byte
}

func (cell *Cell) Encode(toAppend []byte) []byte {
	var data []byte
	switch cell.Type {
	case TypeI64:
		data = make([]byte, 8)
		binary.LittleEndian.PutUint64(data, uint64(cell.I64))
	case TypeStr:
		data = make([]byte, 4+len(cell.Str))
		binary.LittleEndian.PutUint32(data[0:4], uint32(len(cell.Str)))
		copy(data[4:], cell.Str)
	}
	return append(toAppend, data...)
}

func (cell *Cell) Decode(data []byte) (rest []byte, err error) {
	switch cell.Type {
	case TypeI64:
		cell.I64 = int64(binary.LittleEndian.Uint64(data))
		rest = data[8:]
	case TypeStr:
		strLen := binary.LittleEndian.Uint32(data[0:4])
		cell.Str = data[4 : 4+strLen]
		rest = data[4+strLen:]
	}
	return
}

// QzBQWVJJOUhU https://trialofcode.org/
