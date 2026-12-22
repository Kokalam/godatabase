package table

type StmtSelect struct {
	Table string
	Cols  []string
	Keys  []NamedCell
}
type StmtCreatTable struct {
	Table string
	Cols  []Column
	Pkey  []string
}
type StmtInsert struct {
	Table string
	Value []Cell
}
type StmtUpdate struct {
	Table string
	Keys  []NamedCell
	Value []NamedCell
}
type StmtDelete struct {
	Table string
	Keys  []NamedCell
}

type NamedCell struct {
	Column string
	Value  Cell
}
