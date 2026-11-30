package sqlxpattern

import "fmt"

// QueryBuilder Named-parameter (`:name`) কোয়েরিকে positional (`$1, $2`) এ রূপান্তর করার ধারণা।
type NamedQuery struct {
	SQL    string
	Params []any
}

func BindNamed(fields []string, values map[string]any) (NamedQuery, error) {
	params := make([]any, 0, len(fields))
	for _, f := range fields {
		v, ok := values[f]
		if !ok {
			return NamedQuery{}, fmt.Errorf("missing named parameter: %s", f)
		}
		params = append(params, v)
	}
	return NamedQuery{SQL: "INSERT INTO users (name, email) VALUES ($1, $2)", Params: params}, nil
}
