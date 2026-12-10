package event

import (
	"go-projects/backoffice-service/pkg"
)

type Repository interface {
	IGetOneById
	IGetByID
	IGetAll
	ICreate
	ICreateFormFields
	IGetFormFields
	IDecrementQuota
	IIncrementQuota
}

type event struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Repository {
	return &event{
		Package: pkg,
	}
}
