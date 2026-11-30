package lldpatterns

type Query struct {
	Table string
	Limit int
}

type QueryBuilder struct{ q Query }

func NewQueryBuilder(table string) *QueryBuilder { return &QueryBuilder{q: Query{Table: table, Limit: 100}} }
func (b *QueryBuilder) Limit(n int) *QueryBuilder  { b.q.Limit = n; return b }
func (b *QueryBuilder) Build() Query             { return b.q }
