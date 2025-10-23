package services

import (
	"context"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"

	pb "commentsgrpc/proto"

	"commentsgrpc/internal/model"
	pay "commentsgrpc/internal/payload/impl"
	"commentsgrpc/internal/repository"
)

type CommentsService struct {
	pb.UnimplementedCommentsServiceServer

	commentsRepo          repository.CommentsRepository
	commentsDetailsRepo   repository.CommentsDetailsRepository
	commentPayload        *pay.CommentPayloadImpl
	commentDetailsPayload *pay.CommentDetailsPayloadImpl
}

func NewCommentsService(
	commentsRepo repository.CommentsRepository,
	commentsDetailsRepo repository.CommentsDetailsRepository,
	commentPayload *pay.CommentPayloadImpl,
	commentDetailsPayload *pay.CommentDetailsPayloadImpl,
) *CommentsService {
	return &CommentsService{
		commentsRepo:          commentsRepo,
		commentsDetailsRepo:   commentsDetailsRepo,
		commentPayload:        commentPayload,
		commentDetailsPayload: commentDetailsPayload,
	}
}

type AddCommentRequest struct {
	CommentText string
	CommentType string
	ContentCode string
	UserCode    string
}

type AddCommentResponse struct {
	CommentCode        string
	CommentDetailsCode string
	CommentCount       int64
}

func (s *CommentsService) AddComment(ctx context.Context, req *AddCommentRequest) (*AddCommentResponse, error) {
	var existingComment *model.Comments
	comments, err := s.commentsRepo.ListComments(ctx)
	if err != nil {
		return nil, err
	}
	for _, c := range comments {
		if c.ContentCode == req.ContentCode && c.CommentType == req.CommentType {
			existingComment = c
			break
		}
	}

	if existingComment != nil {
		detailCode, err := s.commentDetailsPayload.GenerateCommentDetailsCode(ctx)
		if err != nil {
			return nil, err
		}
		commentDetail := &model.CommentsDetails{
			CommentDetailsCode: detailCode,
			CommentCode:        existingComment.CommentCode,
			UserCode:           req.UserCode,
			Comment:            req.CommentText,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}
		_, err = s.commentsDetailsRepo.Create(ctx, commentDetail)
		if err != nil {
			return nil, err
		}
		err = s.commentsRepo.IncrementCommentCount(ctx, existingComment.CommentCode, 1)
		if err != nil {
			return nil, err
		}
		existingComment.CommentCount++
		return &AddCommentResponse{
			CommentCode:        existingComment.CommentCode,
			CommentDetailsCode: detailCode,
			CommentCount:       existingComment.CommentCount,
		}, nil

	} else {
		commentCode, err := s.commentPayload.GenerateCommentCode(ctx)
		if err != nil {
			return nil, err
		}
		newComment := &model.Comments{
			CommentCode:  commentCode,
			ContentCode:  req.ContentCode,
			CommentType:  req.CommentType,
			CommentCount: 1,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		_, err = s.commentsRepo.Create(ctx, newComment)
		if err != nil {
			return nil, err
		}
		detailCode, err := s.commentDetailsPayload.GenerateCommentDetailsCode(ctx)
		if err != nil {
			return nil, err
		}
		commentDetail := &model.CommentsDetails{
			CommentDetailsCode: detailCode,
			CommentCode:        commentCode,
			UserCode:           req.UserCode,
			Comment:            req.CommentText,
			CreatedAt:          time.Now(),
			UpdatedAt:          time.Now(),
		}
		_, err = s.commentsDetailsRepo.Create(ctx, commentDetail)
		if err != nil {
			return nil, err
		}
		return &AddCommentResponse{
			CommentCode:        commentCode,
			CommentDetailsCode: detailCode,
			CommentCount:       1,
		}, nil
	}
}

func (s *CommentsService) CreateComment(ctx context.Context, req *pb.CreateCommentRequest) (*pb.CreateCommentResponse, error) {
	addReq := &AddCommentRequest{
		CommentText: req.Comment,
		CommentType: req.CommentType,
		ContentCode: req.ContentCode,
		UserCode:    req.UserCode,
	}
	res, err := s.AddComment(ctx, addReq)
	if err != nil {
		return nil, err
	}
	return &pb.CreateCommentResponse{
		CommentDetailId: res.CommentDetailsCode,
		CommentCode:     res.CommentCode,
		CommentCount:    res.CommentCount,
	}, nil
}

func (s *CommentsService) GetComment(ctx context.Context, req *pb.GetCommentRequest) (*pb.GetCommentResponse, error) {
	comment, err := s.commentsRepo.GetByCommentCode(ctx, req.CommentCode)
	if err != nil {
		return nil, err
	}

	commentDetails, err := s.commentsDetailsRepo.ListByCommentCode(ctx, req.CommentCode)
	if err != nil {
		return nil, err
	}

	pbComment := &pb.Comment{
		Id:           comment.ID.Hex(),
		CommentCode:  comment.CommentCode,
		ContentCode:  comment.ContentCode,
		CommentType:  comment.CommentType,
		CommentCount: comment.CommentCount,
		CreatedAt:    timestampProto(comment.CreatedAt),
		UpdatedAt:    timestampProto(comment.UpdatedAt),
	}

	var pbDetails []*pb.CommentDetail
	for _, d := range commentDetails {
		pbDetail := &pb.CommentDetail{
			Id:                 d.ID.Hex(),
			CommentDetailsCode: d.CommentDetailsCode,
			CommentCode:        d.CommentCode,
			UserCode:           d.UserCode,
			Comment:            d.Comment,
			CreatedAt:          timestampProto(d.CreatedAt),
			UpdatedAt:          timestampProto(d.UpdatedAt),
		}
		pbDetails = append(pbDetails, pbDetail)
	}

	return &pb.GetCommentResponse{
		Comment:        pbComment,
		CommentDetails: pbDetails,
	}, nil
}

func (s *CommentsService) UpdateCommentDetail(ctx context.Context, req *pb.UpdateCommentDetailRequest) (*pb.UpdateCommentDetailResponse, error) {
	detail, err := s.commentsDetailsRepo.GetByDetailsCode(ctx, req.CommentDetailsCode)
	if err != nil {
		return nil, err
	}

	detail.Comment = req.Comment
	detail.UpdatedAt = time.Now()

	err = s.commentsDetailsRepo.Update(ctx, detail)
	if err != nil {
		return nil, err
	}

	return &pb.UpdateCommentDetailResponse{
		Message: "Mise à jour effectuée",
	}, nil
}

func (s *CommentsService) DeleteCommentDetail(ctx context.Context, req *pb.DeleteCommentDetailRequest) (*pb.DeleteCommentDetailResponse, error) {
	detail, err := s.commentsDetailsRepo.GetByDetailsCode(ctx, req.CommentDetailsCode)
	if err != nil {
		return nil, err
	}

	err = s.commentsDetailsRepo.Delete(ctx, req.CommentDetailsCode)
	if err != nil {
		return nil, err
	}

	_ = s.commentsRepo.IncrementCommentCount(ctx, detail.CommentCode, -1)

	return &pb.DeleteCommentDetailResponse{
		Message: "Suppression effectuée",
	}, nil
}

func (s *CommentsService) ListComments(ctx context.Context, req *pb.ListCommentsRequest) (*pb.ListCommentsResponse, error) {
	comments, err := s.commentsRepo.ListComments(ctx)
	if err != nil {
		return nil, err
	}

	var pbComments []*pb.Comment
	for _, comment := range comments {
		details, err := s.commentsDetailsRepo.ListByCommentCode(ctx, comment.CommentCode)
		if err != nil {
			return nil, err
		}

		var pbDetails []*pb.CommentDetail
		for _, d := range details {
			pbDetail := &pb.CommentDetail{
				Id:                 d.ID.Hex(),
				CommentDetailsCode: d.CommentDetailsCode,
				CommentCode:        d.CommentCode,
				UserCode:           d.UserCode,
				Comment:            d.Comment,
				CreatedAt:          timestampProto(d.CreatedAt),
				UpdatedAt:          timestampProto(d.UpdatedAt),
			}
			pbDetails = append(pbDetails, pbDetail)
		}

		pbComment := &pb.Comment{
			Id:           comment.ID.Hex(),
			CommentCode:  comment.CommentCode,
			ContentCode:  comment.ContentCode,
			CommentType:  comment.CommentType,
			CommentCount: comment.CommentCount,
			CreatedAt:    timestampProto(comment.CreatedAt),
			UpdatedAt:    timestampProto(comment.UpdatedAt),
		}
		pbComments = append(pbComments, pbComment)
	}

	return &pb.ListCommentsResponse{
		Comments: pbComments,
	}, nil
}

func timestampProto(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}
