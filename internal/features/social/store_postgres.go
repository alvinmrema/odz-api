package social

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) ActiveTipsterExists(ctx context.Context, tipsterUserID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM tipster_profiles tp
			INNER JOIN users u ON u.id = tp.user_id
			WHERE tp.user_id = $1
			  AND tp.status = 'active'
			  AND u.email_verified = true
		)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var exists bool
	if err := s.db.QueryRowContext(ctx, query, tipsterUserID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (s *PostgresStore) PublishedBetslipBelongsToTipster(ctx context.Context, betslipID, tipsterUserID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM betslips
			WHERE id = $1
			  AND tipster_user_id = $2
			  AND status = 'published'
			  AND published_at IS NOT NULL
		)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var exists bool
	if err := s.db.QueryRowContext(ctx, query, betslipID, tipsterUserID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (s *PostgresStore) InsertPost(ctx context.Context, post CreatePost) error {
	query := `
		INSERT INTO posts (
			id, tipster_user_id, betslip_id, content, image_url, post_type, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		post.ID,
		post.TipsterUserID,
		post.BetslipID,
		post.Content,
		post.ImageURL,
		post.PostType,
		post.Status,
		post.CreatedAt,
		post.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetPostByID(ctx context.Context, postID uuid.UUID, viewerUserID *uuid.UUID) (*Post, error) {
	query := postSelectSQL(`
		WHERE p.id = $2
		  AND p.status = 'published'
		  AND tp.status = 'active'
		  AND u.email_verified = true`)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row := s.db.QueryRowContext(ctx, query, nullableUUIDArg(viewerUserID), postID)
	post, err := scanPost(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return post, nil
}

func (s *PostgresStore) ListPosts(ctx context.Context, filter PostListFilter) ([]Post, int, error) {
	countWhere, countArgs := postListWhere(filter, 0)
	listWhere, listFilterArgs := postListWhere(filter, 1)

	countQuery := `SELECT COUNT(*) ` + countWhere

	listArgs := append([]any{nullableUUIDArg(filter.ViewerUserID)}, listFilterArgs...)
	listQuery := postSelectSQL(listWhere) + fmt.Sprintf(
		" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d",
		len(listArgs)+1,
		len(listArgs)+2,
	)
	listArgs = append(listArgs, filter.Limit, filter.Offset)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	posts := []Post{}
	for rows.Next() {
		post, err := scanPost(rows)
		if err != nil {
			return nil, 0, err
		}
		posts = append(posts, *post)
	}
	return posts, total, rows.Err()
}

func postListWhere(filter PostListFilter, placeholderOffset int) (string, []any) {
	baseWhere := `
		FROM posts p
		INNER JOIN tipster_profiles tp ON tp.user_id = p.tipster_user_id
		INNER JOIN users u ON u.id = p.tipster_user_id
		WHERE p.status = 'published'
		  AND tp.status = 'active'
		  AND u.email_verified = true`

	args := []any{}
	if filter.TipsterUserID != nil {
		args = append(args, *filter.TipsterUserID)
		baseWhere += fmt.Sprintf(" AND p.tipster_user_id = $%d", placeholderOffset+len(args))
	}
	if filter.FollowingOnly {
		args = append(args, *filter.ViewerUserID)
		baseWhere += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM follows f_filter
			WHERE f_filter.tipster_user_id = p.tipster_user_id
			  AND f_filter.follower_user_id = $%d
		)`, placeholderOffset+len(args))
	}

	return baseWhere, args
}

func (s *PostgresStore) InsertComment(ctx context.Context, comment CreateComment) error {
	query := `
		INSERT INTO comments (id, post_id, parent_id, user_id, content, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		comment.ID,
		comment.PostID,
		comment.ParentID,
		comment.UserID,
		comment.Content,
		comment.CreatedAt,
		comment.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetCommentByID(ctx context.Context, commentID uuid.UUID, viewerUserID *uuid.UUID) (*Comment, error) {
	query := commentSelectSQL(`
		WHERE c.id = $2
		  AND p.status = 'published'`)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	row := s.db.QueryRowContext(ctx, query, nullableUUIDArg(viewerUserID), commentID)
	comment, err := scanComment(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return comment, nil
}

func (s *PostgresStore) ListComments(ctx context.Context, filter CommentListFilter) ([]Comment, int, error) {
	countQuery := `SELECT COUNT(*) FROM comments WHERE post_id = $1`
	listQuery := commentSelectSQL(`
		WHERE c.post_id = $2
		  AND p.status = 'published'`) + ` ORDER BY c.created_at ASC LIMIT $3 OFFSET $4`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, filter.PostID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, nullableUUIDArg(filter.ViewerUserID), filter.PostID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	comments := []Comment{}
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, 0, err
		}
		comments = append(comments, *comment)
	}
	return comments, total, rows.Err()
}

func (s *PostgresStore) ParentCommentBelongsToPost(ctx context.Context, parentID, postID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM comments WHERE id = $1 AND post_id = $2)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var exists bool
	if err := s.db.QueryRowContext(ctx, query, parentID, postID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (s *PostgresStore) FollowTipster(ctx context.Context, followID, followerID, tipsterUserID uuid.UUID, createdAt time.Time) error {
	query := `
		INSERT INTO follows (id, follower_user_id, tipster_user_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (follower_user_id, tipster_user_id) DO NOTHING`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, followID, followerID, tipsterUserID, createdAt)
	return err
}

func (s *PostgresStore) UnfollowTipster(ctx context.Context, followerID, tipsterUserID uuid.UUID) error {
	query := `DELETE FROM follows WHERE follower_user_id = $1 AND tipster_user_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, followerID, tipsterUserID)
	return err
}

func (s *PostgresStore) ListFollowing(ctx context.Context, filter FollowListFilter) ([]Follow, int, error) {
	countQuery := `SELECT COUNT(*) FROM follows WHERE follower_user_id = $1`
	listQuery := `
		SELECT f.id, f.follower_user_id, f.tipster_user_id, tp.display_name, f.created_at
		FROM follows f
		INNER JOIN tipster_profiles tp ON tp.user_id = f.tipster_user_id
		WHERE f.follower_user_id = $1
		ORDER BY f.created_at DESC
		LIMIT $2 OFFSET $3`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, filter.FollowerID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, filter.FollowerID, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	follows := []Follow{}
	for rows.Next() {
		var follow Follow
		if err := rows.Scan(
			&follow.ID,
			&follow.FollowerID,
			&follow.TipsterUserID,
			&follow.DisplayName,
			&follow.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		follows = append(follows, follow)
	}
	return follows, total, rows.Err()
}

func (s *PostgresStore) LikePost(ctx context.Context, likeID, postID, userID uuid.UUID, createdAt time.Time) error {
	query := `
		INSERT INTO post_likes (id, post_id, user_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (post_id, user_id) DO NOTHING`
	return s.execLike(ctx, query, likeID, postID, userID, createdAt)
}

func (s *PostgresStore) UnlikePost(ctx context.Context, postID, userID uuid.UUID) error {
	query := `DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2`
	return s.execDelete(ctx, query, postID, userID)
}

func (s *PostgresStore) LikeComment(ctx context.Context, likeID, commentID, userID uuid.UUID, createdAt time.Time) error {
	query := `
		INSERT INTO comment_likes (id, comment_id, user_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (comment_id, user_id) DO NOTHING`
	return s.execLike(ctx, query, likeID, commentID, userID, createdAt)
}

func (s *PostgresStore) UnlikeComment(ctx context.Context, commentID, userID uuid.UUID) error {
	query := `DELETE FROM comment_likes WHERE comment_id = $1 AND user_id = $2`
	return s.execDelete(ctx, query, commentID, userID)
}

func (s *PostgresStore) execLike(ctx context.Context, query string, id, targetID, userID uuid.UUID, createdAt time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, id, targetID, userID, createdAt)
	return err
}

func (s *PostgresStore) execDelete(ctx context.Context, query string, targetID, userID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, targetID, userID)
	return err
}

func postSelectSQL(where string) string {
	return `
		SELECT
			p.id,
			p.tipster_user_id,
			tp.display_name,
			p.betslip_id,
			p.content,
			p.image_url,
			p.post_type,
			p.status,
			p.created_at,
			p.updated_at,
			(SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id) AS like_count,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) AS comment_count,
			($1::uuid IS NOT NULL AND EXISTS (
				SELECT 1 FROM post_likes viewer_likes
				WHERE viewer_likes.post_id = p.id
				  AND viewer_likes.user_id = $1
			)) AS liked_by_viewer,
			($1::uuid IS NOT NULL AND EXISTS (
				SELECT 1 FROM follows viewer_follows
				WHERE viewer_follows.tipster_user_id = p.tipster_user_id
				  AND viewer_follows.follower_user_id = $1
			)) AS following_tipster
		FROM posts p
		INNER JOIN tipster_profiles tp ON tp.user_id = p.tipster_user_id
		INNER JOIN users u ON u.id = p.tipster_user_id
		` + where
}

func commentSelectSQL(where string) string {
	return `
		SELECT
			c.id,
			c.post_id,
			c.parent_id,
			c.user_id,
			u.username,
			u.avatar_url,
			c.content,
			c.created_at,
			c.updated_at,
			(SELECT COUNT(*) FROM comment_likes cl WHERE cl.comment_id = c.id) AS like_count,
			($1::uuid IS NOT NULL AND EXISTS (
				SELECT 1 FROM comment_likes viewer_likes
				WHERE viewer_likes.comment_id = c.id
				  AND viewer_likes.user_id = $1
			)) AS liked_by_viewer
		FROM comments c
		INNER JOIN posts p ON p.id = c.post_id
		INNER JOIN users u ON u.id = c.user_id
		` + where
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPost(row scanner) (*Post, error) {
	var post Post
	var betslipID uuid.NullUUID
	var imageURL sql.NullString
	if err := row.Scan(
		&post.ID,
		&post.TipsterUserID,
		&post.TipsterName,
		&betslipID,
		&post.Content,
		&imageURL,
		&post.PostType,
		&post.Status,
		&post.CreatedAt,
		&post.UpdatedAt,
		&post.LikeCount,
		&post.CommentCount,
		&post.LikedByViewer,
		&post.FollowingTipster,
	); err != nil {
		return nil, err
	}
	if betslipID.Valid {
		post.BetslipID = &betslipID.UUID
	}
	if imageURL.Valid {
		post.ImageURL = &imageURL.String
	}
	return &post, nil
}

func scanComment(row scanner) (*Comment, error) {
	var comment Comment
	var parentID uuid.NullUUID
	var avatarURL sql.NullString
	if err := row.Scan(
		&comment.ID,
		&comment.PostID,
		&parentID,
		&comment.UserID,
		&comment.Username,
		&avatarURL,
		&comment.Content,
		&comment.CreatedAt,
		&comment.UpdatedAt,
		&comment.LikeCount,
		&comment.LikedByViewer,
	); err != nil {
		return nil, err
	}
	if parentID.Valid {
		comment.ParentID = &parentID.UUID
	}
	if avatarURL.Valid {
		comment.AvatarURL = &avatarURL.String
	}
	return &comment, nil
}

func nullableUUIDArg(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return *value
}
