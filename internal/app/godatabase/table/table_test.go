package table

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTableByPKey(t *testing.T) {
	db := DB{}
	db.KV.Path = ".test_db"
	defer os.Remove(".test_db")

	os.Remove(".test_db")
	err := db.Open()
	assert.Nil(t, err)
	defer db.Close()

	schema := &Schema{
		Table: "link",
		Cols: []Column{
			{Name: "time", Type: TypeI64},
			{Name: "src", Type: TypeStr},
			{Name: "dst", Type: TypeStr},
		},
		PKey: []int{1, 2}, // (src, dst)
	}

	row := Row{
		Cell{Type: TypeI64, I64: 123},
		Cell{Type: TypeStr, Str: []byte("a")},
		Cell{Type: TypeStr, Str: []byte("b")},
	}
	ok, err := db.Select(schema, row)
	assert.True(t, !ok && err == nil)

	updated, err := db.Insert(schema, row)
	assert.True(t, updated && err == nil)

	out := Row{
		Cell{},
		Cell{Type: TypeStr, Str: []byte("a")},
		Cell{Type: TypeStr, Str: []byte("b")},
	}
	ok, err = db.Select(schema, out)
	assert.True(t, ok && err == nil)
	assert.Equal(t, row, out)

	row[0].I64 = 456
	updated, err = db.Update(schema, row)
	assert.True(t, updated && err == nil)

	ok, err = db.Select(schema, out)
	assert.True(t, ok && err == nil)
	assert.Equal(t, row, out)

	deleted, err := db.Delete(schema, row)
	assert.True(t, deleted && err == nil)

	ok, err = db.Select(schema, row)
	assert.True(t, !ok && err == nil)
}

func TestSQLByPKey(t *testing.T) {
	db := DB{}
	db.KV.Path = ".test_db"
	defer os.Remove(db.KV.Path)

	os.Remove(db.KV.Path)
	err := db.Open()
	assert.Nil(t, err)
	defer db.Close()

	whereBobAlice := []NamedCell{
		{Column: "dst", Value: Cell{Type: TypeStr, Str: []byte("alice")}},
		{Column: "src", Value: Cell{Type: TypeStr, Str: []byte("bob")}},
	}
	// select time from link where dst = 'alice' and src = 'bob';
	selectTime := &StmtSelect{Table: "link", Cols: []string{"time"}, Keys: whereBobAlice}

	// create table link (time int64, src string, dst string, primary key (src, dst));
	_, err = db.ExecStmt(&StmtCreatTable{
		Table: "link",
		Cols: []Column{
			{Name: "time", Type: TypeI64},
			{Name: "src", Type: TypeStr},
			{Name: "dst", Type: TypeStr},
		},
		Pkey: []string{"src", "dst"},
	})
	require.Nil(t, err)

	// insert into link values (123, 'bob', 'alice');
	r, err := db.ExecStmt(&StmtInsert{
		Table: "link",
		Value: []Cell{
			{Type: TypeI64, I64: 123},
			{Type: TypeStr, Str: []byte("bob")},
			{Type: TypeStr, Str: []byte("alice")},
		},
	})
	require.Nil(t, err)
	require.Equal(t, 1, r.Updated)

	r, err = db.ExecStmt(selectTime)
	require.Nil(t, err)
	require.Equal(t, []Row{{Cell{Type: TypeI64, I64: 123}}}, r.Values)

	// update link set time = 456 where dst = 'alice' and src = 'bob';
	r, err = db.ExecStmt(&StmtUpdate{
		Table: "link",
		Value: []NamedCell{{Column: "time", Value: Cell{Type: TypeI64, I64: 456}}},
		Keys:  whereBobAlice,
	})
	require.Nil(t, err)
	require.Equal(t, 1, r.Updated)

	r, err = db.ExecStmt(selectTime)
	require.Nil(t, err)
	require.Equal(t, []Row{{Cell{Type: TypeI64, I64: 456}}}, r.Values)

	// reopen
	err = db.Close()
	require.Nil(t, err)
	db = DB{}
	db.KV.Path = ".test_db"
	err = db.Open()
	require.Nil(t, err)

	// delete from link where src = 'bob' and dst = 'alice';
	r, err = db.ExecStmt(&StmtDelete{
		Table: "link",
		Keys: []NamedCell{
			{Column: "src", Value: Cell{Type: TypeStr, Str: []byte("bob")}},
			{Column: "dst", Value: Cell{Type: TypeStr, Str: []byte("alice")}},
		},
	})
	require.Nil(t, err)
	require.Equal(t, 1, r.Updated)

	r, err = db.ExecStmt(selectTime)
	require.Nil(t, err)
	require.Equal(t, 0, len(r.Values))
}

// QzBQWVJJOUhU https://trialofcode.org/
