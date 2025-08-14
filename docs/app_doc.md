# APP DOC

The structure is DDD - Domain Driven Design.

## APP Initialize and Run
```go
/** cmd **/
/** for api **/
api/main.go

/** for cli **/
cli/main.go
```

##

## Business Logic
```go
/** domain/model **/
user.go
package model

/** domain/service **/
service.go
package service

/** domain/repository **/
/** that're repository interface will connect with related database repo. **/
repository.go
package repository
```

## Infrastructure
Database, External service ( such as payment ), Logger are included.

Database - connection, migration, seed methods

```go
/** database **/
infrastructure/database/database.go

package database

```

External - payment service, crm service integration
```go
/** database **/
infrastructure/payment/payment.go

package payment

infrastructure/crm/crm.go

package crm

```

## PKG
It can be included share packages.


## Handler
It can be included rest, kafka and so on.

### Rest Api

Rest init
```go
/** app - that's for int routers, servers and handler ( controller ) **/
rest/init.go

rest/route.go

rest/server.go

package rest

```

router
```go
/** rest router **/
rest/router/user_route.go

package router

```

controller
```go
/** rest controller **/
rest/controller/controller.go

package controller

```

dto
```go
/** rest dto **/
rest/dto/dto.go

package dto

```
### Rest Api

Kafka init
```go
/** app - that's for kafka producer and consumer **/
package kafka

```

## Dependency Injection

- domain
- config/app.go
```go

domain/model/model.go
domain/service/service.go

// to app.go config

config/app.go

```

- rest
```go

config/app.go
rest/controller/controller.go

// to rest/init.go

rest/init.go
 /**     ---    **//

rest/router/route.go

// connect to server.go

rest/server.go

// connect to cmd/api/main.go
cmd/api/main.go
```
