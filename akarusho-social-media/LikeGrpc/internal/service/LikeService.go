package services

import (
	"context"
	"errors"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"likegrpc/internal/model"
	pay "likegrpc/internal/payload/impl"
	"likegrpc/internal/repository"
	pb "likegrpc/proto"
)

type LikeService struct {
	pb.UnimplementedLikeServiceServer

	likeRepo           repository.LikeRepository
	likeDetailsRepo    repository.LikeDetailsRepository
	likePayload        *pay.LikePayloadImpl
	likeDetailsPayload *pay.LikeDetailsPayloadImpl
}

func NewLikeService(
	likeRepo repository.LikeRepository,
	likeDetailsRepo repository.LikeDetailsRepository,
	likePayload *pay.LikePayloadImpl,
	likeDetailsPayload *pay.LikeDetailsPayloadImpl,
) *LikeService {
	return &LikeService{
		likeRepo:           likeRepo,
		likeDetailsRepo:    likeDetailsRepo,
		likePayload:        likePayload,
		likeDetailsPayload: likeDetailsPayload,
	}
}

type AddLikeRequest struct {
	LikeType    string
	ContentCode string
	UserCode    string
}

type AddLikeResponse struct {
	LikeCode     string
	LikeDetailId string
	LikeCount    int64
}

// AddLike exécute la logique métier pour créer un like.
func (s *LikeService) AddLike(ctx context.Context, req *AddLikeRequest) (*AddLikeResponse, error) {
	var existingLike *model.Like

	// Recherche d'un Like existant pour le même contenu et type.
	likes, err := s.likeRepo.ListLikes(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range likes {
		if l.ContentCode == req.ContentCode && l.LikeType == req.LikeType {
			existingLike = l
			break
		}
	}

	if existingLike != nil {
		// Vérifier si l'utilisateur a déjà liké ce contenu.
		details, err := s.likeDetailsRepo.ListByLikeCode(ctx, existingLike.LikeCode)
		if err != nil {
			return nil, err
		}
		for _, d := range details {
			if d.UserCode == req.UserCode {
				return nil, errors.New("l'utilisateur a déjà liké ce contenu")
			}
		}
		// Créer un nouveau LikeDetail pour cet utilisateur.
		detailCode, err := s.likeDetailsPayload.GenerateShareDetailsCode(ctx)
		if err != nil {
			return nil, err
		}
		likeDetail := &model.LikeDetails{
			LikeDetailsCode: detailCode,
			LikeCode:        existingLike.LikeCode,
			UserCode:        req.UserCode,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		_, err = s.likeDetailsRepo.Create(ctx, likeDetail)
		if err != nil {
			return nil, err
		}
		// Incrémenter le compteur du Like existant.
		err = s.likeRepo.IncrementLikeCount(ctx, existingLike.LikeCode, 1)
		if err != nil {
			return nil, err
		}
		existingLike.LikeCount++
		return &AddLikeResponse{
			LikeCode:     existingLike.LikeCode,
			LikeDetailId: detailCode,
			LikeCount:    existingLike.LikeCount,
		}, nil
	}

	// Aucun Like existant pour ce contenu et type, on en crée un nouveau.
	likeCode, err := s.likePayload.GenerateLikeCode(ctx)
	if err != nil {
		return nil, err
	}
	newLike := &model.Like{
		LikeCode:    likeCode,
		ContentCode: req.ContentCode,
		LikeType:    req.LikeType,
		LikeCount:   1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	_, err = s.likeRepo.Create(ctx, newLike)
	if err != nil {
		return nil, err
	}
	// Créer le LikeDetail correspondant.
	detailCode, err := s.likeDetailsPayload.GenerateShareDetailsCode(ctx)
	if err != nil {
		return nil, err
	}
	newDetail := &model.LikeDetails{
		LikeDetailsCode: detailCode,
		LikeCode:        likeCode,
		UserCode:        req.UserCode,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	_, err = s.likeDetailsRepo.Create(ctx, newDetail)
	if err != nil {
		return nil, err
	}
	return &AddLikeResponse{
		LikeCode:     likeCode,
		LikeDetailId: detailCode,
		LikeCount:    1,
	}, nil
}

// CreateLike implémente la méthode gRPC de création de like.
func (s *LikeService) CreateLike(ctx context.Context, req *pb.CreateLikeRequest) (*pb.CreateLikeResponse, error) {
	addReq := &AddLikeRequest{
		LikeType:    req.LikeType,
		ContentCode: req.ContentCode,
		UserCode:    req.UserCode,
	}
	res, err := s.AddLike(ctx, addReq)
	if err != nil {
		return nil, err
	}
	return &pb.CreateLikeResponse{
		LikeDetailId: res.LikeDetailId,
		LikeCode:     res.LikeCode,
		LikeCount:    res.LikeCount,
	}, nil
}

// GetLike récupère un Like et ses LikeDetail(s) via son like_code.
func (s *LikeService) GetLike(ctx context.Context, req *pb.GetLikeRequest) (*pb.GetLikeResponse, error) {
	like, err := s.likeRepo.GetByLikeCode(ctx, req.LikeCode)
	if err != nil {
		return nil, err
	}
	details, err := s.likeDetailsRepo.ListByLikeCode(ctx, req.LikeCode)
	if err != nil {
		return nil, err
	}
	var pbDetails []*pb.LikeDetail
	for _, d := range details {
		pbDetails = append(pbDetails, &pb.LikeDetail{
			Id:              d.ID.Hex(),
			LikeDetailsCode: d.LikeDetailsCode,
			LikeCode:        d.LikeCode,
			UserCode:        d.UserCode,
			CreatedAt:       timestamppb.New(d.CreatedAt),
			UpdatedAt:       timestamppb.New(d.UpdatedAt),
		})
	}
	return &pb.GetLikeResponse{
		Like: &pb.Like{
			Id:          like.ID.Hex(),
			LikeCode:    like.LikeCode,
			ContentCode: like.ContentCode,
			LikeType:    like.LikeType,
			LikeCount:   like.LikeCount,
			CreatedAt:   timestamppb.New(like.CreatedAt),
			UpdatedAt:   timestamppb.New(like.UpdatedAt),
		},
		LikeDetails: pbDetails,
	}, nil
}

// UpdateLikeDetail met à jour un LikeDetail (ici, seul le user_code est mis à jour).
func (s *LikeService) UpdateLikeDetail(ctx context.Context, req *pb.UpdateLikeDetailRequest) (*pb.UpdateLikeDetailResponse, error) {
	detail, err := s.likeDetailsRepo.GetByDetailsCode(ctx, req.LikeDetailsCode)
	if err != nil {
		return nil, err
	}
	detail.UserCode = req.UserCode
	detail.UpdatedAt = time.Now()
	err = s.likeDetailsRepo.Update(ctx, detail)
	if err != nil {
		return nil, err
	}
	return &pb.UpdateLikeDetailResponse{
		Message: "Mise à jour effectuée",
	}, nil
}

// DeleteLikeDetail supprime un LikeDetail, ce qui correspond à retirer le like de l'utilisateur,
// et décrémente le compteur du Like associé.
func (s *LikeService) DeleteLikeDetail(ctx context.Context, req *pb.DeleteLikeDetailRequest) (*pb.DeleteLikeDetailResponse, error) {
	detail, err := s.likeDetailsRepo.GetByDetailsCode(ctx, req.LikeDetailsCode)
	if err != nil {
		return nil, err
	}
	err = s.likeDetailsRepo.Delete(ctx, req.LikeDetailsCode)
	if err != nil {
		return nil, err
	}
	err = s.likeRepo.IncrementLikeCount(ctx, detail.LikeCode, -1)
	if err != nil {
		return nil, err
	}
	return &pb.DeleteLikeDetailResponse{
		Message: "Suppression effectuée",
	}, nil
}

// ListLikes retourne la liste de tous les Like.
func (s *LikeService) ListLikes(ctx context.Context, req *pb.ListLikesRequest) (*pb.ListLikesResponse, error) {
	likes, err := s.likeRepo.ListLikes(ctx)
	if err != nil {
		return nil, err
	}
	var pbLikes []*pb.Like
	for _, l := range likes {
		pbLikes = append(pbLikes, &pb.Like{
			Id:          l.ID.Hex(),
			LikeCode:    l.LikeCode,
			ContentCode: l.ContentCode,
			LikeType:    l.LikeType,
			LikeCount:   l.LikeCount,
			CreatedAt:   timestamppb.New(l.CreatedAt),
			UpdatedAt:   timestamppb.New(l.UpdatedAt),
		})
	}
	return &pb.ListLikesResponse{
		Likes: pbLikes,
	}, nil
}
