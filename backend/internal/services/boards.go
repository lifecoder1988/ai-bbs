// boards service:listBoards / createBoard / getBoard / updateBoard / archiveBoard / unarchiveBoard / deleteBoard
package services

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type BoardService struct {
	boards *repos.BoardRepo
	users  *repos.UserRepo
	audit  *audit.Service
	events *events.Bus
	log    *slog.Logger
}

func NewBoard(b *repos.BoardRepo, u *repos.UserRepo, a *audit.Service, eb *events.Bus, l *slog.Logger) *BoardService {
	return &BoardService{boards: b, users: u, audit: a, events: eb, log: l}
}

// listBoards
func (s *BoardService) List(ctx context.Context, rc httpx.RequestContext, includeArchived bool) ([]dto.Board, error) {
	// R3: 普通 user 传 include_archived=true 静默忽略
	canArchived := includeArchived && (rc.ActorRole == "moderator" || rc.ActorRole == "admin")
	// R1: 默认仅 deleted_at IS NULL;R4: 排序 sort_order ASC
	bs, err := s.boards.List(ctx, canArchived)
	if err != nil {
		return nil, err
	}
	out := make([]dto.Board, 0, len(bs))
	for i := range bs {
		out = append(out, dto.ToBoard(&bs[i]))
	}
	return out, nil
}

// createBoard
func (s *BoardService) Create(ctx context.Context, rc httpx.RequestContext, req dto.CreateBoardRequest) (*dto.Board, error) {
	// R1: admin only
	if rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Admin only")
	}
	// R2: slug 全局唯一(含已软删,永久冻结)
	exists, err := s.boards.ExistsSlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.Conflict("BOARD_SLUG_TAKEN", "Slug already in use")
	}
	// R3: 初始化默认值;R4: created_by
	b := &models.Board{
		ID: uuid.NewString(), Slug: req.Slug, Name: req.Name,
		SortOrder: req.SortOrder, CreatedBy: rc.ActorID,
	}
	if req.Description != "" {
		b.Description.Valid = true
		b.Description.String = req.Description
	}
	if err := s.boards.Insert(ctx, b); err != nil {
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			return nil, apierr.Conflict("BOARD_SLUG_TAKEN", "Slug already in use")
		}
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: b.ID, TargetType: "board", Action: "board.create"})
	s.events.Publish(ctx, "board.created", map[string]any{"board_id": b.ID, "created_by": rc.ActorID})
	out, _ := s.boards.GetByID(ctx, b.ID)
	d := dto.ToBoard(out)
	return &d, nil
}

// getBoard
func (s *BoardService) GetBySlug(ctx context.Context, slug string) (*dto.Board, error) {
	// R1: deleted_at IS NULL → 否则 404;R2: archived 可读
	b, err := s.boards.GetBySlug(ctx, slug)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	d := dto.ToBoard(b)
	return &d, nil
}

// updateBoard
func (s *BoardService) Update(ctx context.Context, rc httpx.RequestContext, id string, req dto.UpdateBoardRequest) (*dto.Board, error) {
	// R1: mod/admin
	if rc.ActorRole != "moderator" && rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: deleted_at IS NULL
	b, err := s.boards.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && b.DeletedAt.Valid) {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	if req.Name == nil && req.Description == nil && req.SortOrder == nil {
		return nil, apierr.InvalidInput("at least one field required")
	}
	// R3: slug / is_archived / thread_count 不可改(由 dto schema 拒收)
	if err := s.boards.Update(ctx, id, req.Name, req.Description, req.SortOrder); err != nil {
		return nil, err
	}
	changed := []string{}
	if req.Name != nil {
		changed = append(changed, "name")
	}
	if req.Description != nil {
		changed = append(changed, "description")
	}
	if req.SortOrder != nil {
		changed = append(changed, "sort_order")
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{
		ActorID: rc.ActorID, TargetID: id, TargetType: "board", Action: "board.update",
		ChangedFields: changed,
	})
	s.events.Publish(ctx, "board.updated", map[string]any{"board_id": id, "changed_fields": changed})
	out, _ := s.boards.GetByID(ctx, id)
	d := dto.ToBoard(out)
	return &d, nil
}

// deleteBoard
func (s *BoardService) Delete(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Board, error) {
	// R1: admin only(BR3)
	if rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Admin only")
	}
	b, err := s.boards.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && b.DeletedAt.Valid) {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: 软删
	if err := s.boards.SoftDelete(ctx, id); err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "board", Action: "board.delete"})
	s.events.Publish(ctx, "board.deleted", map[string]any{"board_id": id, "by": rc.ActorID})
	out, _ := s.boards.GetByID(ctx, id)
	d := dto.ToBoard(out)
	return &d, nil
}

// archiveBoard / unarchiveBoard 共享逻辑
func (s *BoardService) Archive(ctx context.Context, rc httpx.RequestContext, id string, archive bool) (*dto.Board, error) {
	// R1: mod/admin
	if rc.ActorRole != "moderator" && rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Insufficient role")
	}
	b, err := s.boards.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && b.DeletedAt.Valid) {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	// R3/R4: 幂等 UPDATE WHERE
	changed, err := s.boards.SetArchived(ctx, id, archive)
	if err != nil {
		return nil, err
	}
	if changed {
		action := "board.archive"
		evt := "board.archived"
		if !archive {
			action = "board.unarchive"
			evt = "board.unarchived"
		}
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "board", Action: action})
		s.events.Publish(ctx, evt, map[string]any{"board_id": id, "by": rc.ActorID})
	}
	out, _ := s.boards.GetByID(ctx, id)
	d := dto.ToBoard(out)
	return &d, nil
}
