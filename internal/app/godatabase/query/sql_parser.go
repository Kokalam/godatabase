package query

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Kokalam/godatabase/internal/app/godatabase/table"
)

type Parser struct {
	buf string
	pos int
}

func NewParser(s string) Parser {
	return Parser{buf: s, pos: 0}
}

func isSpace(ch byte) bool {
	switch ch {
	case '\t', '\n', '\v', '\f', '\r', ' ':
		return true
	}
	return false
}
func isAlpha(ch byte) bool {
	return 'a' <= (ch|32) && (ch|32) <= 'z'
}
func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
func isNameStart(ch byte) bool {
	return isAlpha(ch) || ch == '_'
}
func isNameContinue(ch byte) bool {
	return isAlpha(ch) || isDigit(ch) || ch == '_'
}
func isSeparator(ch byte) bool {
	return ch < 128 && !isNameContinue(ch)
}

func (p *Parser) skipSpaces() {
	for p.pos < len(p.buf) && isSpace(p.buf[p.pos]) {
		p.pos += 1
	}
}

func (p *Parser) tryKeyword(kws ...string) bool {
	for _, kw := range kws {
		p.skipSpaces()
		if p.pos+len(kw) > len(p.buf) || !strings.EqualFold(kw, p.buf[p.pos:p.pos+len(kw)]) {
			return false
		}
		if p.pos+len(kw) < len(p.buf) && !isSeparator(p.buf[p.pos+len(kw)]) {
			return false
		}
		p.pos += len(kw)
	}
	return true
}

func (p *Parser) tryPunctuation(tok string) bool {
	p.skipSpaces()
	if !(p.pos+len(tok) <= len(p.buf) && p.buf[p.pos:p.pos+len(tok)] == tok) {
		return false
	}
	p.pos += len(tok)
	return true
}

func (p *Parser) tryName() (string, bool) {
	p.skipSpaces()
	if !isNameStart(p.buf[p.pos]) {
		return "", false
	}
	start := p.pos
	for p.pos < len(p.buf) && isNameContinue(p.buf[p.pos]) {
		p.pos++
	}
	return string(p.buf[start:p.pos]), true
}

func (p *Parser) parseValue(out *table.Cell) error {
	p.skipSpaces()
	if p.pos >= len(p.buf) {
		return errors.New("expect value")
	}
	ch := p.buf[p.pos]
	if ch == '"' || ch == '\'' {
		return p.parseString(out)
	} else if isDigit(ch) || ch == '-' || ch == '+' {
		return p.parseInt(out)
	} else {
		return errors.New("expect value")
	}
}

func (p *Parser) parseString(out *table.Cell) error {
	delimiter := p.buf[p.pos]
	escaped := false
	var builder strings.Builder
	for {
		p.pos++
		if p.pos >= len(p.buf) {
			return errors.New("Missing end delimiter for string")
		}
		if !escaped && p.buf[p.pos] == delimiter {
			p.pos++
			break
		}
		if !escaped && p.buf[p.pos] == '\\' {
			escaped = true
			continue
		}
		escaped = false
		if err := builder.WriteByte(p.buf[p.pos]); err != nil {
			return err
		}
	}
	out.Type = table.TypeStr
	out.Str = []byte(builder.String())
	return nil
}

func (p *Parser) parseInt(out *table.Cell) (err error) {
	start := p.pos
	if p.buf[p.pos] == '-' || p.buf[p.pos] == '+' {
		p.pos++
	}
	for p.pos < len(p.buf) && isDigit(p.buf[p.pos]) {
		p.pos++
	}
	if out.I64, err = strconv.ParseInt(p.buf[start:p.pos], 10, 64); err != nil {
		return
	}
	out.Type = table.TypeI64
	return
}

func (p *Parser) parseEqual(out *table.NamedCell) error {
	var ok bool
	out.Column, ok = p.tryName()
	if !ok {
		return errors.New("expect column")
	}
	if !p.tryPunctuation("=") {
		return errors.New("expect =")
	}
	return p.parseValue(&out.Value)
}

func (p *Parser) parseSelect(out *table.StmtSelect) error {
	for !p.tryKeyword("FROM") {
		if len(out.Cols) > 0 && !p.tryPunctuation(",") {
			return errors.New("expect comma")
		}
		if name, ok := p.tryName(); ok {
			out.Cols = append(out.Cols, name)
		} else {
			return errors.New("expect column")
		}
	}
	if len(out.Cols) == 0 {
		return errors.New("expect column list")
	}
	var ok bool
	if out.Table, ok = p.tryName(); !ok {
		return errors.New("expect table name")
	}
	return p.parseWhere(&out.Keys)
}

func (p *Parser) parseWhere(out *[]table.NamedCell) error {
	if !p.tryKeyword("WHERE") {
		return errors.New("expect WHERE keyword")
	}
	for !p.tryPunctuation(";") {
		if len(*out) > 0 && !p.tryKeyword("AND") {
			return errors.New("expected AND keyword")
		}
		cell := table.NamedCell{}
		if err := p.parseEqual(&cell); err != nil {
			return err
		}
		*out = append(*out, cell)
	}
	if len(*out) == 0 {
		return errors.New("expected keys in WHERE statement")
	}
	return nil
}

func (p *Parser) parseCreateTable(out *table.StmtCreatTable) error {
	if table, ok := p.tryName(); ok {
		out.Table = table
	} else {
		return errors.New("expected table name")
	}

	if !p.tryPunctuation("(") {
		return errors.New("expected opening parentheses")
	}

	for !p.tryPunctuation(")") {
		if len(out.Cols) > 0 && !p.tryPunctuation(",") {
			return errors.New("expected comma")
		}
		if p.tryKeyword("primary", "key") {
			p.parsePrimaryKey(out)
			continue
		}
		p.parseColumn(out)
	}
	if len(out.Cols) == 0 {
		return errors.New("expected columns")
	}
	if len(out.Pkey) == 0 {
		return errors.New("expected primary key")
	}
	if !p.tryPunctuation(";") {
		return errors.New("expected semi-colon")
	}
	return nil
}

func (p *Parser) parseColumn(out *table.StmtCreatTable) error {
	col := table.Column{}
	if colName, ok := p.tryName(); ok {
		col.Name = colName
	} else {
		return errors.New("expected column name")
	}

	if colType, ok := p.tryName(); ok {
		switch colType {
		case "string":
			col.Type = table.TypeStr
		case "int64":
			col.Type = table.TypeI64
		default:
			return errors.New("unkown column type")
		}
	} else {
		return errors.New("expected column type")
	}
	out.Cols = append(out.Cols, col)
	return nil
}

func (p *Parser) parsePrimaryKey(out *table.StmtCreatTable) error {
	if !p.tryPunctuation("(") {
		return errors.New("expected opening parentheses")
	}

	for !p.tryPunctuation(")") {
		if len(out.Pkey) > 0 && !p.tryPunctuation(",") {
			return errors.New("expected comma")
		}
		if name, ok := p.tryName(); ok {
			out.Pkey = append(out.Pkey, name)
		} else {
			return errors.New("expected column name")
		}
	}
	return nil
}

func (p *Parser) parseInsert(out *table.StmtInsert) error {
	if table, ok := p.tryName(); ok {
		out.Table = table
	} else {
		return errors.New("expected table name")
	}

	if !p.tryKeyword("VALUES") {
		return errors.New("expected keyword")
	}
	if !p.tryPunctuation("(") {
		return errors.New("expected opening parentheses")
	}

	for !p.tryPunctuation(")") {
		if len(out.Value) > 0 && !p.tryPunctuation(",") {
			return errors.New("expected comma")
		}
		cell := table.Cell{}
		if err := p.parseValue(&cell); err != nil {
			return err
		}
		out.Value = append(out.Value, cell)
	}
	if len(out.Value) == 0 {
		return errors.New("expected values to set")
	}
	if !p.tryPunctuation(";") {
		return errors.New("expected semi-colon")
	}
	return nil
}

func (p *Parser) parseUpdate(out *table.StmtUpdate) error {
	if table, ok := p.tryName(); ok {
		out.Table = table
	} else {
		return errors.New("expected table name")
	}

	if !p.tryKeyword("SET") {
		return errors.New("expected keyword")
	}
	for !p.tryKeyword("WHERE") {
		if len(out.Value) > 0 && !p.tryPunctuation(",") {
			return errors.New("expected comma")
		}
		cell := table.NamedCell{}
		if err := p.parseEqual(&cell); err != nil {
			return err
		}
		out.Value = append(out.Value, cell)
	}
	if len(out.Value) == 0 {
		return errors.New("expected values to set")
	}
	p.pos -= len("WHERE")
	return p.parseWhere(&out.Keys)
}

func (p *Parser) parseDelete(out *table.StmtDelete) error {
	if table, ok := p.tryName(); ok {
		out.Table = table
	} else {
		return errors.New("expected table name")
	}

	return p.parseWhere(&out.Keys)
}

func (p *Parser) parseStmt() (out interface{}, err error) {
	if p.tryKeyword("SELECT") {
		stmt := &table.StmtSelect{}
		err = p.parseSelect(stmt)
		out = stmt
	} else if p.tryKeyword("CREATE", "TABLE") {
		stmt := &table.StmtCreatTable{}
		err = p.parseCreateTable(stmt)
		out = stmt
	} else if p.tryKeyword("INSERT", "INTO") {
		stmt := &table.StmtInsert{}
		err = p.parseInsert(stmt)
		out = stmt
	} else if p.tryKeyword("UPDATE") {
		stmt := &table.StmtUpdate{}
		err = p.parseUpdate(stmt)
		out = stmt
	} else if p.tryKeyword("DELETE", "FROM") {
		stmt := &table.StmtDelete{}
		err = p.parseDelete(stmt)
		out = stmt
	} else {
		err = errors.New("unknown statement")
	}
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (p *Parser) isEnd() bool {
	p.skipSpaces()
	return p.pos >= len(p.buf)
}

// QzBQWVJJOUhU https://trialofcode.org/
