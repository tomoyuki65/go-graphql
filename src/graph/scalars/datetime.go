package scalars

import (
	"fmt"
	"time"

	"github.com/99designs/gqlgen/graphql"
)

// Goのtime.Time型をGraphQLのモデル用にフォーマット変換
func MarshalDateTime(t time.Time) graphql.Marshaler {
	return graphql.MarshalString(t.Format(time.RFC3339))
}

// Goのtime.Timeがnilの場合（*time.Time）
func MarshalNullableDateTime(t *time.Time) graphql.Marshaler {
	if t == nil {
		return graphql.Null
	}
	return MarshalDateTime(*t)
}

// Goのtime.Time型へのフォーマット変換
func UnmarshalDateTime(v interface{}) (time.Time, error) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, fmt.Errorf("DateTime must be a string")
	}
	return time.Parse(time.RFC3339, s)
}
