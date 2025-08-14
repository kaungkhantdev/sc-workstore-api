# FLOW OF SERVICE

## internal/config

Config which includes service's configuration. In there, app.go is the init of service, repository.

If you need to add new service and repo, you have to add in app.go as well.

## internal/domain

Domain in which includes model, service and repository. If you need to add business logic service, you can create in those.
```go
 make init in ##internal/config/app.go
```

## internal/handler

That's will handle deliver various services.