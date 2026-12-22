package query

import (
	"testing"

	"github.com/Kokalam/godatabase/internal/app/godatabase/table"
	"github.com/stretchr/testify/assert"
)

func TestParseName(t *testing.T) {
	p := NewParser(" a b0 _0_ 123 ")
	name, ok := p.tryName()
	assert.True(t, ok && name == "a")
	name, ok = p.tryName()
	assert.True(t, ok && name == "b0")
	name, ok = p.tryName()
	assert.True(t, ok && name == "_0_")
	_, ok = p.tryName()
	assert.False(t, ok)
}

func TestParseKeyword(t *testing.T) {
	p := NewParser(" select  HELLO ")
	assert.False(t, p.tryKeyword("sel"))
	assert.True(t, p.tryKeyword("SELECT"))
	assert.True(t, p.tryKeyword("hello") && p.isEnd())
}

func testParseValue(t *testing.T, s string, ref table.Cell) {
	p := NewParser(s)
	out := table.Cell{}
	err := p.parseValue(&out)
	assert.Nil(t, err)
	assert.True(t, p.isEnd())
	assert.Equal(t, ref, out)
}

func TestParseValue(t *testing.T) {
	testParseValue(t, " -123 ", table.Cell{Type: table.TypeI64, I64: -123})
	testParseValue(t, ` 'abc\'\"d' `, table.Cell{Type: table.TypeStr, Str: []byte("abc'\"d")})
	testParseValue(t, ` "abc\'\"d" `, table.Cell{Type: table.TypeStr, Str: []byte("abc'\"d")})
}

func testParseStmt(t *testing.T, s string, ref interface{}) {
	p := NewParser(s)
	out, err := p.parseStmt()
	assert.Nil(t, err)
	assert.True(t, p.isEnd())
	assert.Equal(t, ref, out)
}

func TestParseStmt(t *testing.T) {
	var stmt interface{}
	s := "select a from t where c=1;"
	stmt = &table.StmtSelect{
		Table: "t",
		Cols:  []string{"a"},
		Keys:  []table.NamedCell{{Column: "c", Value: table.Cell{Type: table.TypeI64, I64: 1}}},
	}
	testParseStmt(t, s, stmt)

	s = "select a,b_02 from T where c=1 and d='e';"
	stmt = &table.StmtSelect{
		Table: "T",
		Cols:  []string{"a", "b_02"},
		Keys: []table.NamedCell{
			{Column: "c", Value: table.Cell{Type: table.TypeI64, I64: 1}},
			{Column: "d", Value: table.Cell{Type: table.TypeStr, Str: []byte("e")}},
		},
	}
	testParseStmt(t, s, stmt)

	s = "select a, b_02 from T where c = 1 and d = 'e' ; "
	testParseStmt(t, s, stmt)

	s = "create table t (a string, b int64, primary key (b));"
	stmt = &table.StmtCreatTable{
		Table: "t",
		Cols:  []table.Column{{"a", table.TypeStr}, {"b", table.TypeI64}},
		Pkey:  []string{"b"},
	}
	testParseStmt(t, s, stmt)

	s = "insert into t values (1, 'hi');"
	stmt = &table.StmtInsert{
		Table: "t",
		Value: []table.Cell{{Type: table.TypeI64, I64: 1}, {Type: table.TypeStr, Str: []byte("hi")}},
	}
	testParseStmt(t, s, stmt)

	s = "update t set a = 1, b = 2 where c = 3 and d = 4;"
	stmt = &table.StmtUpdate{
		Table: "t",
		Value: []table.NamedCell{{"a", table.Cell{Type: table.TypeI64, I64: 1}}, {"b", table.Cell{Type: table.TypeI64, I64: 2}}},
		Keys:  []table.NamedCell{{"c", table.Cell{Type: table.TypeI64, I64: 3}}, {"d", table.Cell{Type: table.TypeI64, I64: 4}}},
	}
	testParseStmt(t, s, stmt)

	s = "delete from t where c = 3 and d = 4;"
	stmt = &table.StmtDelete{
		Table: "t",
		Keys:  []table.NamedCell{{"c", table.Cell{Type: table.TypeI64, I64: 3}}, {"d", table.Cell{Type: table.TypeI64, I64: 4}}},
	}
	testParseStmt(t, s, stmt)
}
