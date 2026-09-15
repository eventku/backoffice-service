# backoffice-service

Author (organizer) auth & event management for WarTicket, split out of
`order-service`. Same hexagonal architecture: Go + Fiber + GORM + Redis + dig.

Owns: author register/login/refresh (JWT), event CRUD, event registration
form definitions. Listens on `:8081` by default.

`order-service` still keeps its own read-only copy of the event repository
(same `events`/`event_form_fields` tables) for ticket purchase/redeem, and
its own copy of the JWT-validating middleware — the two services must point
at the same Postgres database and share `JWT_SECRET` for now. See
`../docs/PRD.md` §12 for the follow-up needed to split the database properly.

## how to install
```
go mod tidy
```

## how to run
```
go run ./app
```

## migrations / seed
```
make migrate-up
make seed
```
