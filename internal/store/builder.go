package store

import (
	"fmt"
	"strings"
)

type updateInsertBuilder struct {
	cols []string
	vals []any
}

func (b *updateInsertBuilder) Add(col string, v any) {
	b.cols = append(b.cols, col)
	b.vals = append(b.vals, v)
}

func (b *updateInsertBuilder) AddString(col string, v *string) {
	if v == nil {
		return
	}
	b.Add(col, *v)
}

// AddBytes adds a blob column. An empty (non-nil) slice is stored as NULL.
func (b *updateInsertBuilder) AddBytes(col string, v *[]byte) {
	if v == nil {
		return
	}
	if len(*v) == 0 {
		b.Add(col, nil)
		return
	}
	b.Add(col, *v)
}

func (b *updateInsertBuilder) AddInt64(col string, v *int64) {
	if v == nil {
		return
	}
	b.Add(col, *v)
}

// AddRef adds a foreign key column. A value of 0 is stored as NULL.
func (b *updateInsertBuilder) AddRef(col string, v *int64) {
	if v == nil {
		return
	}
	if *v == 0 {
		b.Add(col, nil)
		return
	}
	b.Add(col, *v)
}

func (b *updateInsertBuilder) UpdateSQL(table string, where string) (string, []any) {
	set := make([]string, len(b.cols))
	for i, col := range b.cols {
		set[i] = col + " = ?"
	}
	q := fmt.Sprintf("UPDATE %s SET %s WHERE %s", table, strings.Join(set, ", "), where)
	return q, b.vals
}

func (b *updateInsertBuilder) InsertSQL(table string) (string, []any) {
	vals := strings.TrimSuffix(strings.Repeat("?,", len(b.vals)), ",")
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(b.cols, ", "), vals)
	return q, b.vals
}
