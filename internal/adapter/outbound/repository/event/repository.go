package event

import (
	"go-projects/backoffice-service/pkg"
)

type Repository interface {
	IGetOneById
	IGetAll
	ICreate
	ICreateFormFields
	IGetFormFields
}

type event struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Repository {
	return &event{
		Package: pkg,
	}
}
