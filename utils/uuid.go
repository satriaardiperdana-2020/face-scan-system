package utils

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ConvertGoogleUUIDToPgtypeUUID mengkonversi github.com/google/uuid.UUID ke pgtype.UUID
func ConvertGoogleUUIDToPgtypeUUID(googleUUID uuid.UUID) pgtype.UUID {
	return pgtype.UUID{
		Bytes: googleUUID, // UUID dari google/uuid adalah [16]byte yang kompatibel
		Valid: true,
	}
}
