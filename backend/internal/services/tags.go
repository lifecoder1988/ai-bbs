// tags service:listTags / createTag / getTag / updateTag / deleteTag / listTagThreads
package services

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type TagService struct {
	tags    *repos.TagRepo
	threads *repos.ThreadRepo
	users   *repos.UserRepo
	audit   *audit.Service
	events  *events.Bus
	log     *slog.Logger
}

func NewTag(t *repos.TagRepo, th *repos.ThreadRepo, u *repos.UserRepo, a *audit.Service, eb *events.Bus, l *slog.Logger) *TagService {
	return &TagService{tags: t, threads: th, users: u, audit: a, events: eb, log: l}
}

// listTags
func (s *TagService) List(ctx context.Context, sortBy, q string, limit int) (*dto.Page[dto.Tag], error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	switch sortBy {
	case "name", "created_at", "usage_count":
	case "":
		sortBy = "usage_count"
	default:
		return nil, apierr.InvalidInput("invalid sort")
	}
	// R2: q 转义由 repo 处理
	ts, err := s.tags.List(ctx, sortBy, q, limit)
	if err != nil {
		return nil, err
	}
	out := make([]dto.Tag, 0, len(ts))
	for i := range ts {
		out = append(out, dto.ToTag(&ts[i]))
	}
	return &dto.Page[dto.Tag]{Items: out, Pagination: dto.Pagination{HasMore: false}}, nil
}

// createTag
func (s *TagService) Create(ctx context.Context, rc httpx.RequestContext, req dto.CreateTagRequest) (*dto.Tag, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R1: active user
	actor, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil || actor.Status != "active" || actor.DeletedAt.Valid {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account disabled")
	}
	// R3: name trim 非空
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apierr.InvalidInput("name required")
	}
	// R2: slug UNIQUE WHERE deleted_at IS NULL(tag.slug 允许复用,与 user/board 不同)
	exists, err := s.tags.ExistsActiveSlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.Conflict("TAG_SLUG_TAKEN", "Slug already in use")
	}
	t := &models.Tag{
		ID: uuid.NewString(), Slug: req.Slug, Name: name, CreatedBy: rc.ActorID,
	}
	if req.Description != "" {
		t.Description.Valid = true
		t.Description.String = req.Description
	}
	if err := s.tags.Insert(ctx, t); err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: t.ID, TargetType: "tag", Action: "tag.create"})
	s.events.Publish(ctx, "tag.created", map[string]any{"tag_id": t.ID, "slug": t.Slug, "created_by": rc.ActorID})
	d := dto.ToTag(t)
	return &d, nil
}

// getTag
func (s *TagService) GetBySlug(ctx context.Context, slug string) (*dto.Tag, error) {
	t, err := s.tags.GetBySlugActive(ctx, slug)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("TAG_NOT_FOUND", "Tag not found")
	}
	if err != nil {
		return nil, err
	}
	d := dto.ToTag(t)
	return &d, nil
}

// updateTag
func (s *TagService) Update(ctx context.Context, rc httpx.RequestContext, id string, req dto.UpdateTagRequest) (*dto.Tag, error) {
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	t, err := s.tags.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("TAG_NOT_FOUND", "Tag not found")
	}
	if err != nil {
		return nil, err
	}
	if req.Name == nil && req.Description == nil {
		return nil, apierr.InvalidInput("at least one field required")
	}
	// R3: slug 不可改(由 DTO 拒收)
	if err := s.tags.Update(ctx, id, req.Name, req.Description); err != nil {
		return nil, err
	}
	changed := []string{}
	if req.Name != nil {
		changed = append(changed, "name")
	}
	if req.Description != nil {
		changed = append(changed, "description")
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "tag", Action: "tag.update", ChangedFields: changed})
	s.events.Publish(ctx, "tag.updated", map[string]any{"tag_id": id, "changed_fields": changed})
	out, _ := s.tags.GetByID(ctx, id)
	d := dto.ToTag(out)
	return &d, nil
}

// deleteTag
func (s *TagService) Delete(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Tag, error) {
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	t, err := s.tags.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("TAG_NOT_FOUND", "Tag not found")
	}
	if err != nil {
		return nil, err
	}
	if err := s.tags.SoftDelete(ctx, id); err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "tag", Action: "tag.delete"})
	s.events.Publish(ctx, "tag.deleted", map[string]any{"tag_id": id})
	out, _ := s.tags.GetByID(ctx, id)
	d := dto.ToTag(out)
	return &d, nil
}

// listTagThreads
func (s *TagService) ListThreads(ctx context.Context, slug string, limit int) (*dto.Page[dto.ThreadSummary], error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	t, err := s.tags.GetBySlugActive(ctx, slug)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("TAG_NOT_FOUND", "Tag not found")
	}
	if err != nil {
		return nil, err
	}
	ts, err := s.threads.ListByTag(ctx, t.ID, limit)
	if err != nil {
		return nil, err
	}
	// 批量加载 authors + tags 由 ThreadService 复用辅助方法。简单起见此处直接构造。
	authorIDs := map[string]bool{}
	tids := []string{}
	for i := range ts {
		authorIDs[ts[i].CreatedBy] = true
		tids = append(tids, ts[i].ID)
	}
	authors := map[string]*models.User{}
	for aid := range authorIDs {
		if u, err := s.users.GetByID(ctx, aid); err == nil {
			authors[aid] = u
		}
	}
	tagMap, _ := s.tags.ListTagsOfThreads(ctx, tids)
	items := make([]dto.ThreadSummary, 0, len(ts))
	for i := range ts {
		t := &ts[i]
		sum := dto.ThreadSummary{
			ID: t.ID, BoardID: t.BoardID, Title: t.Title, Status: t.Status,
			IsPinned: t.IsPinned, PostCount: t.PostCount, ViewCount: t.ViewCount,
			LastPostAt: nullTimePtr(t.LastPostAt), CreatedAt: t.CreatedAt, CreatedBy: t.CreatedBy,
		}
		if au, ok := authors[t.CreatedBy]; ok {
			p := dto.ToUserPublic(au)
			sum.Author = &p
		}
		for _, tg := range tagMap[t.ID] {
			sum.Tags = append(sum.Tags, dto.ToTag(&tg))
		}
		items = append(items, sum)
	}
	return &dto.Page[dto.ThreadSummary]{Items: items, Pagination: dto.Pagination{HasMore: false}}, nil
}
