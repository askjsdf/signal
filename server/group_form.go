package server

type GroupForm struct {
	ID   uint    `json:"id"`
	Name *string `json:"name"`
}

type ReqGroupAll struct {
	UserID uint `query:"-"` // Set from context
}

type RespGroupAll struct {
	Groups []*GroupForm `json:"groups"`
}

type ReqGroupCreate struct {
	UserID uint    `json:"-"` // Set from context
	Name   *string `json:"name" validate:"required"`
}

type RespGroupCreate struct {
	ID uint `json:"id"`
}

type ReqGroupUpdate struct {
	UserID uint    `param:"-"` // Set from context
	ID     uint    `param:"id" validate:"required"`
	Name   *string `json:"name" validate:"required"`
}

type ReqGroupDelete struct {
	UserID uint `param:"-"` // Set from context
	ID     uint `param:"id" validate:"required"`
}
