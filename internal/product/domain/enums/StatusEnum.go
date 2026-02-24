package product

type StatusEnum string

const (
	Draft     StatusEnum = "DRAFT"
	Active    StatusEnum = "ACTIVE"
	Published StatusEnum = "PUBLISHED"
	Archived  StatusEnum = "ARCHIVED"
)
