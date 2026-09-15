package userAuthor

import "go-projects/backoffice-service/pkg"

type Repository interface {
	ICreate
	IGetByEmail
}

type userAuthor struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Repository {
	return &userAuthor{
		Package: pkg,
	}
}
