package utils

import (
	"github.com/jackc/pgx/v5/pgtype"
)

// Float64ToPgFloat8 mengkonversi float64 ke pgtype.Float8
func Float64ToPgFloat8(value float64) pgtype.Float8 {
	return pgtype.Float8{
		Float64: value,
		Valid:   true,
	}
}

// PgFloat8ToFloat64 mengkonversi pgtype.Float8 ke float64
// Mengembalikan 0.0 jika nilai tidak valid (null)
func PgFloat8ToFloat64(pgValue pgtype.Float8) float64 {
	if !pgValue.Valid {
		return 0.0
	}
	return pgValue.Float64
}

// PgFloat8ToFloat64WithDefault mengkonversi pgtype.Float8 ke float64 dengan default value
func PgFloat8ToFloat64WithDefault(pgValue pgtype.Float8, defaultValue float64) float64 {
	if !pgValue.Valid {
		return defaultValue
	}
	return pgValue.Float64
}
