package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/0x2e/fusion/model"
	"github.com/0x2e/fusion/repo"
	"github.com/labstack/echo/v4"
)

type DailyBriefAPI struct {
	repo *repo.DailyBrief
}

func NewDailyBriefAPI(repo *repo.DailyBrief) *DailyBriefAPI {
	return &DailyBriefAPI{repo: repo}
}

type DailyBriefListResponse struct {
	Briefs []DailyBriefCard `json:"briefs"`
	Total  int64            `json:"total"`
}

type DailyBriefCard struct {
	ID         uint     `json:"id"`
	Date       string   `json:"date"`
	Title      string   `json:"title"`
	Summary    string   `json:"summary"`
	CoverImage *string  `json:"cover_image"`
	Tags       []string `json:"tags"`
	IntelCount int      `json:"intel_count"`
	KeyMetric  string   `json:"key_metric"`
}

func (a *DailyBriefAPI) List(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	userID := GetCurrentUserID(c)

	if limit <= 0 {
		limit = 20
	}

	var briefs []model.DailyBrief
	var total int64
	var err error

	if userID > 0 {
		briefs, total, err = a.repo.ListByUserID(userID, limit, offset)
	} else {
		briefs, total, err = a.repo.List(limit, offset)
	}
	if err != nil {
		return err
	}

	cards := make([]DailyBriefCard, len(briefs))
	for i, b := range briefs {
		var tags []string
		if b.Tags != "" {
			json.Unmarshal([]byte(b.Tags), &tags)
		}
		cards[i] = DailyBriefCard{
			ID:         b.ID,
			Date:       b.Date,
			Title:      b.Title,
			Summary:    b.Summary,
			CoverImage: b.CoverImage,
			Tags:       tags,
			IntelCount: b.IntelCount,
			KeyMetric:  b.KeyMetric,
		}
	}

	return c.JSON(http.StatusOK, DailyBriefListResponse{
		Briefs: cards,
		Total:  total,
	})
}

type DailyBriefDetail struct {
	ID          uint     `json:"id"`
	Date        string   `json:"date"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	CoverImage  *string  `json:"cover_image"`
	Tags        []string `json:"tags"`
	IntelCount  int      `json:"intel_count"`
	KeyMetric   string   `json:"key_metric"`
	HTMLContent string   `json:"html_content"`
}

func (a *DailyBriefAPI) GetByDate(c echo.Context) error {
	date := c.Param("date")
	userID := GetCurrentUserID(c)

	var brief *model.DailyBrief
	var err error

	if userID > 0 {
		brief, err = a.repo.GetByDateAndUserID(date, userID)
	} else {
		brief, err = a.repo.GetByDate(date)
	}
	if err != nil {
		return err
	}

	var tags []string
	if brief.Tags != "" {
		json.Unmarshal([]byte(brief.Tags), &tags)
	}

	return c.JSON(http.StatusOK, DailyBriefDetail{
		ID:          brief.ID,
		Date:        brief.Date,
		Title:       brief.Title,
		Summary:     brief.Summary,
		CoverImage:  brief.CoverImage,
		Tags:        tags,
		IntelCount:  brief.IntelCount,
		KeyMetric:   brief.KeyMetric,
		HTMLContent: brief.HTMLContent,
	})
}

func (a *DailyBriefAPI) GetHTMLByDate(c echo.Context) error {
	date := c.Param("date")
	userID := GetCurrentUserID(c)

	var brief *model.DailyBrief
	var err error

	if userID > 0 {
		brief, err = a.repo.GetByDateAndUserID(date, userID)
	} else {
		brief, err = a.repo.GetByDate(date)
	}
	if err != nil {
		return err
	}
	return c.HTML(http.StatusOK, brief.HTMLContent)
}

type CreateDailyBriefRequest struct {
	UserID      uint     `json:"user_id"` // For external API
	Date        string   `json:"date" validate:"required"`
	Title       string   `json:"title" validate:"required"`
	Summary     string   `json:"summary"`
	CoverImage  *string  `json:"cover_image"`
	Tags        []string `json:"tags"`
	IntelCount  int      `json:"intel_count"`
	KeyMetric   string   `json:"key_metric"`
	HTMLContent string   `json:"html_content" validate:"required"`
	ItemCount   int      `json:"item_count"`
}

func (a *DailyBriefAPI) Create(c echo.Context) error {
	var req CreateDailyBriefRequest
	if err := bindAndValidate(&req, c); err != nil {
		return err
	}

	// user_id is required for external API
	if req.UserID == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "user_id is required")
	}

	tagsJSON, _ := json.Marshal(req.Tags)

	brief := &model.DailyBrief{
		UserID:      req.UserID,
		Date:        req.Date,
		Title:       req.Title,
		Summary:     req.Summary,
		CoverImage:  req.CoverImage,
		Tags:        string(tagsJSON),
		IntelCount:  req.IntelCount,
		KeyMetric:   req.KeyMetric,
		HTMLContent: req.HTMLContent,
		ItemCount:   req.ItemCount,
	}

	if err := a.repo.Upsert(brief); err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Daily brief created/updated successfully",
		"date":    brief.Date,
		"user_id": brief.UserID,
	})
}

func (a *DailyBriefAPI) Delete(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid ID")
	}

	userID := GetCurrentUserID(c)

	if userID > 0 {
		if err := a.repo.DeleteByUserID(uint(id), userID); err != nil {
			return err
		}
	} else {
		if err := a.repo.Delete(uint(id)); err != nil {
			return err
		}
	}

	return c.NoContent(http.StatusNoContent)
}
