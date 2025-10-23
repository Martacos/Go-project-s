package services

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	pb "sharegrpc/proto"

	"sharegrpc/internal/model"
	pay "sharegrpc/internal/payload/impl"
	"sharegrpc/internal/repository"
)

// SharesService implémente pb.SharesServiceServer.
// L'intégration de UnimplementedSharesServiceServer permet de garantir la compatibilité future.
type SharesService struct {
	pb.UnimplementedSharesServiceServer

	sharesRepo          repository.SharesRepository
	shareDetailsRepo    repository.ShareDetailsRepository
	sharePayload        *pay.SharePayloadImpl
	shareDetailsPayload *pay.ShareDetailsPayloadImpl
}

// NewSharesService retourne une instance de SharesService.
func NewSharesService(
	sharesRepo repository.SharesRepository,
	shareDetailsRepo repository.ShareDetailsRepository,
	sharePayload *pay.SharePayloadImpl,
	shareDetailsPayload *pay.ShareDetailsPayloadImpl,
) *SharesService {
	return &SharesService{
		sharesRepo:          sharesRepo,
		shareDetailsRepo:    shareDetailsRepo,
		sharePayload:        sharePayload,
		shareDetailsPayload: shareDetailsPayload,
	}
}

// Ces types internes structurent la logique métier.
type AddShareRequest struct {
	ShareType   string // Type du partage (ex. social, direct, etc.)
	ContentCode string // Code identifiant le contenu à partager
	SendCode    string // Code de l'expéditeur
	ReceiveCode string // Code du destinataire
}

type AddShareResponse struct {
	ShareCode     string // Code du Share principal
	ShareDetailId string // Code du détail créé
	ShareCount    int64  // Nombre de partages (mis à jour)
}

// AddShare exécute la logique métier pour créer ou mettre à jour un Share.
// Si un Share existe déjà pour le même ContentCode et ShareType, on ajoute un ShareDetail et on incrémente le compteur.
// Sinon, on crée un nouveau Share et son détail associé.
func (s *SharesService) AddShare(ctx context.Context, req *AddShareRequest) (*AddShareResponse, error) {
	// Rechercher un Share existant via ListShares.
	var existingShare *model.Shares
	shares, err := s.sharesRepo.ListShares(ctx)
	if err != nil {
		return nil, err
	}
	for _, sh := range shares {
		if sh.ContentCode == req.ContentCode && sh.ShareType == req.ShareType {
			existingShare = sh
			break
		}
	}

	// S'il existe déjà, ajouter un détail et incrémenter le compteur.
	if existingShare != nil {
		// Générer un code pour le détail.
		detailCode, err := s.shareDetailsPayload.GenerateShareDetailsCode(ctx)
		if err != nil {
			return nil, err
		}
		// Créer un nouveau ShareDetail.
		shareDetail := &model.ShareDetails{
			ShareDetailsCode: detailCode,
			ShareCode:        existingShare.ShareCode,
			SendCode:         req.SendCode,
			ReceiveCode:      req.ReceiveCode,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
		_, err = s.shareDetailsRepo.Create(ctx, shareDetail)
		if err != nil {
			return nil, err
		}
		// Incrémenter le compteur du Share existant.
		err = s.sharesRepo.IncrementShareCount(ctx, existingShare.ShareCode, 1)
		if err != nil {
			return nil, err
		}
		existingShare.ShareCount++
		return &AddShareResponse{
			ShareCode:     existingShare.ShareCode,
			ShareDetailId: detailCode,
			ShareCount:    existingShare.ShareCount,
		}, nil
	}

	// Sinon, créer un nouveau Share et son ShareDetail associé.
	shareCode, err := s.sharePayload.GenerateShareCode(ctx)
	if err != nil {
		return nil, err
	}
	newShare := &model.Shares{
		ShareCode:   shareCode,
		ContentCode: req.ContentCode,
		ShareType:   req.ShareType,
		ShareCount:  1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	_, err = s.sharesRepo.Create(ctx, newShare)
	if err != nil {
		return nil, err
	}
	// Générer un code pour le détail.
	detailCode, err := s.shareDetailsPayload.GenerateShareDetailsCode(ctx)
	if err != nil {
		return nil, err
	}
	shareDetail := &model.ShareDetails{
		ShareDetailsCode: detailCode,
		ShareCode:        shareCode,
		SendCode:         req.SendCode,
		ReceiveCode:      req.ReceiveCode,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	_, err = s.shareDetailsRepo.Create(ctx, shareDetail)
	if err != nil {
		return nil, err
	}

	return &AddShareResponse{
		ShareCode:     shareCode,
		ShareDetailId: detailCode,
		ShareCount:    1,
	}, nil
}

//=============================================================================
// Implémentation des méthodes gRPC définies dans pb.SharesServiceServer
//=============================================================================

// CreateShare crée (ou met à jour) un Share et ajoute un ShareDetail.
func (s *SharesService) CreateShare(ctx context.Context, req *pb.CreateShareRequest) (*pb.CreateShareResponse, error) {
	addReq := &AddShareRequest{
		ShareType:   req.ShareType,
		ContentCode: req.ContentCode,
		SendCode:    req.SendCode,
		ReceiveCode: req.ReceiveCode,
	}
	res, err := s.AddShare(ctx, addReq)
	if err != nil {
		return nil, err
	}
	return &pb.CreateShareResponse{
		ShareDetailId: res.ShareDetailId,
		ShareCode:     res.ShareCode,
		ShareCount:    res.ShareCount,
	}, nil
}

// GetShare récupère un Share et ses ShareDetail(s) à partir du share_code.
func (s *SharesService) GetShare(ctx context.Context, req *pb.GetShareRequest) (*pb.GetShareResponse, error) {
	// Obtenir le Share par son code.
	share, err := s.sharesRepo.GetByShareCode(ctx, req.ShareCode)
	if err != nil {
		return nil, err
	}
	// Obtenir la liste des ShareDetail pour ce Share.
	shareDetails, err := s.shareDetailsRepo.ListByShareCode(ctx, req.ShareCode)
	if err != nil {
		return nil, err
	}

	// Conversion des modèles internes vers les messages proto.
	pbShare := &pb.Share{
		Id:          share.ID.Hex(),
		ShareCode:   share.ShareCode,
		ContentCode: share.ContentCode,
		ShareType:   share.ShareType,
		ShareCount:  share.ShareCount,
		CreatedAt:   timestampProto(share.CreatedAt),
		UpdatedAt:   timestampProto(share.UpdatedAt),
	}

	var pbDetails []*pb.ShareDetail
	for _, d := range shareDetails {
		pbDetail := &pb.ShareDetail{
			Id:               d.ID.Hex(),
			ShareDetailsCode: d.ShareDetailsCode,
			ShareCode:        d.ShareCode,
			SendCode:         d.SendCode,
			ReceiveCode:      d.ReceiveCode,
			CreatedAt:        timestampProto(d.CreatedAt),
			UpdatedAt:        timestampProto(d.UpdatedAt),
		}
		pbDetails = append(pbDetails, pbDetail)
	}

	return &pb.GetShareResponse{
		Share:        pbShare,
		ShareDetails: pbDetails,
	}, nil
}

// UpdateShareDetail met à jour le détail d'un Share existant.
func (s *SharesService) UpdateShareDetail(ctx context.Context, req *pb.UpdateShareDetailRequest) (*pb.UpdateShareDetailResponse, error) {
	// Récupérer d'abord le ShareDetail à mettre à jour.
	detail, err := s.shareDetailsRepo.GetByDetailsCode(ctx, req.ShareDetailsCode)
	if err != nil {
		return nil, err
	}
	// Mettre à jour les champs d'expéditeur et de destinataire.
	detail.SendCode = req.SendCode
	detail.ReceiveCode = req.ReceiveCode
	detail.UpdatedAt = time.Now()
	err = s.shareDetailsRepo.Update(ctx, detail)
	if err != nil {
		return nil, err
	}
	return &pb.UpdateShareDetailResponse{
		Message: "Mise à jour effectuée",
	}, nil
}

// DeleteShareDetail supprime un ShareDetail et décrémente le compteur du Share associé.
func (s *SharesService) DeleteShareDetail(ctx context.Context, req *pb.DeleteShareDetailRequest) (*pb.DeleteShareDetailResponse, error) {
	// Récupérer le ShareDetail afin d'obtenir le code du Share associé.
	detail, err := s.shareDetailsRepo.GetByDetailsCode(ctx, req.ShareDetailsCode)
	if err != nil {
		return nil, err
	}
	// Supprimer le ShareDetail.
	err = s.shareDetailsRepo.Delete(ctx, req.ShareDetailsCode)
	if err != nil {
		return nil, err
	}
	// Décrémenter le compteur du Share associé.
	_ = s.sharesRepo.IncrementShareCount(ctx, detail.ShareCode, -1)
	return &pb.DeleteShareDetailResponse{
		Message: "Suppression effectuée",
	}, nil
}

// ListShares retourne la liste de tous les Shares disponibles.
func (s *SharesService) ListShares(ctx context.Context, req *pb.ListSharesRequest) (*pb.ListSharesResponse, error) {
	shares, err := s.sharesRepo.ListShares(ctx)
	if err != nil {
		return nil, err
	}
	var pbShares []*pb.Share
	for _, share := range shares {
		pbShare := &pb.Share{
			Id:          share.ID.Hex(),
			ShareCode:   share.ShareCode,
			ContentCode: share.ContentCode,
			ShareType:   share.ShareType,
			ShareCount:  share.ShareCount,
			CreatedAt:   timestampProto(share.CreatedAt),
			UpdatedAt:   timestampProto(share.UpdatedAt),
		}
		pbShares = append(pbShares, pbShare)
	}
	return &pb.ListSharesResponse{
		Shares: pbShares,
	}, nil
}

func timestampProto(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}
