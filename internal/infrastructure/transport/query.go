package transport

import (
	"fmt"
	"net/url"
	"sort"
)

// EncodeQuery flattens a (possibly nested) query parameter map into a
// url.Values, matching Increase's filter parameter conventions: nested
// maps become dotted keys (created_at: {after: x} -> "created_at.after"),
// and slices are comma-joined ("status.in": [a, b] -> "a,b"). Nil values
// are omitted entirely so zero-value struct fields don't leak into the
// query string.
func EncodeQuery(query map[string]any) url.Values {
	values := url.Values{}
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		flatten(values, k, query[k])
	}
	return values
}

func flatten(values url.Values, key string, value any) {
	if value == nil {
		return
	}
	switch v := value.(type) {
	case map[string]any:
		subKeys := make([]string, 0, len(v))
		for sk := range v {
			subKeys = append(subKeys, sk)
		}
		sort.Strings(subKeys)
		for _, sk := range subKeys {
			flatten(values, key+"."+sk, v[sk])
		}
	case []string:
		if len(v) == 0 {
			return
		}
		joined := v[0]
		for _, s := range v[1:] {
			joined += "," + s
		}
		values.Set(key, joined)
	case []any:
		if len(v) == 0 {
			return
		}
		joined := fmt.Sprintf("%v", v[0])
		for _, s := range v[1:] {
			joined += "," + fmt.Sprintf("%v", s)
		}
		values.Set(key, joined)
	case *string:
		if v != nil {
			values.Set(key, *v)
		}
	case *bool:
		if v != nil {
			values.Set(key, fmt.Sprintf("%t", *v))
		}
	case *int:
		if v != nil {
			values.Set(key, fmt.Sprintf("%d", *v))
		}
	case *int64:
		if v != nil {
			values.Set(key, fmt.Sprintf("%d", *v))
		}
	default:
		values.Set(key, fmt.Sprintf("%v", v))
	}
}
