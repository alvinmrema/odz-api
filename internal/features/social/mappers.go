package social

import "time"

func postResponse(post Post) PostResponse {
	var betslipID *string
	if post.BetslipID != nil {
		value := post.BetslipID.String()
		betslipID = &value
	}
	return PostResponse{
		ID: post.ID.String(),
		Tipster: TipsterSummaryResponse{
			UserID:      post.TipsterUserID.String(),
			DisplayName: post.TipsterName,
			IsFollowing: post.FollowingTipster,
		},
		BetslipID:     betslipID,
		Content:       post.Content,
		ImageURL:      post.ImageURL,
		PostType:      string(post.PostType),
		Status:        string(post.Status),
		LikeCount:     post.LikeCount,
		CommentCount:  post.CommentCount,
		LikedByViewer: post.LikedByViewer,
		CreatedAt:     formatTime(post.CreatedAt),
		UpdatedAt:     formatTime(post.UpdatedAt),
	}
}

func commentResponse(comment Comment) CommentResponse {
	var parentID *string
	if comment.ParentID != nil {
		value := comment.ParentID.String()
		parentID = &value
	}
	return CommentResponse{
		ID:       comment.ID.String(),
		PostID:   comment.PostID.String(),
		ParentID: parentID,
		User: CommentUserResponse{
			UserID:    comment.UserID.String(),
			Username:  comment.Username,
			AvatarURL: comment.AvatarURL,
		},
		Content:       comment.Content,
		LikeCount:     comment.LikeCount,
		LikedByViewer: comment.LikedByViewer,
		CreatedAt:     formatTime(comment.CreatedAt),
		UpdatedAt:     formatTime(comment.UpdatedAt),
	}
}

func followResponse(follow Follow) FollowResponse {
	return FollowResponse{
		ID:            follow.ID.String(),
		TipsterUserID: follow.TipsterUserID.String(),
		DisplayName:   follow.DisplayName,
		CreatedAt:     formatTime(follow.CreatedAt),
	}
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}
