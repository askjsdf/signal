package server

import "time"

type ItemFeed struct {
	ID   uint    `json:"id"`
	Name *string `json:"name"`
	Link *string `json:"link"`
}

type ItemForm struct {
	ID        uint       `json:"id"`
	Title     *string    `json:"title"`
	Link      *string    `json:"link"`
	GUID      *string    `json:"guid"`
	Content   *string    `json:"content"`
	Unread    *bool      `json:"unread"`
	Bookmark  *bool      `json:"bookmark"`
	PubDate   *time.Time `json:"pub_date"`
	UpdatedAt *time.Time `json:"updated_at"`
	Feed      ItemFeed   `json:"feed"`
}

type ReqItemList struct {
	Paginate
	UserID       uint    `query:"user_id"`           // For external API; internal API sets from context
	Keyword      *string `query:"keyword"`
	FeedID       *uint   `query:"feed_id"`
	GroupID      *uint   `query:"group_id"`
	Unread       *bool   `query:"unread"`
	Bookmark     *bool   `query:"bookmark"`
	PubDateAfter *string `query:"pub_date_after"` // ISO 8601 format, e.g. "2024-01-01T00:00:00Z"
}

type RespItemList struct {
	Total *int        `json:"total"`
	Items []*ItemForm `json:"items"`
}

type ReqItemGet struct {
	UserID uint `param:"-"` // Set from context
	ID     uint `param:"id" validate:"required"`
}

type RespItemGet ItemForm

type ReqItemBatchGet struct {
	UserID uint   `query:"user_id"`                    // For external API; internal API sets from context
	IDs    string `query:"ids" validate:"required"` // comma-separated IDs, e.g. "1,2,3,4,5"
}

type RespItemBatchGet struct {
	Items []*ItemForm `json:"items"`
}

type ReqItemDelete struct {
	UserID uint `param:"-"` // Set from context
	ID     uint `param:"id" validate:"required"`
}

type ReqItemUpdateUnread struct {
	UserID uint   `json:"-"` // Set from context
	IDs    []uint `json:"ids" validate:"required"`
	Unread *bool  `json:"unread" validate:"required"`
}

type ReqItemUpdateBookmark struct {
	UserID   uint  `param:"-"` // Set from context
	ID       uint  `param:"id" validate:"required"`
	Bookmark *bool `json:"bookmark" validate:"required"`
}
