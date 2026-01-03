package constant

import "github.com/google/uuid"

var (
	RoleAdmin   = uuid.MustParse("2b055cb8-df34-11f0-8e63-66de32dbe509")
	RoleUser    = uuid.MustParse("2b056136-df34-11f0-8e63-66de32dbe509")
	RoleStudent = uuid.MustParse("5b2294ba-df34-11f0-8e63-66de32dbe509")
	RoleTeacher = uuid.MustParse("9b0d1196-e875-11f0-93c1-66de32dbe508")
)
