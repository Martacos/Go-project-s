// service/text_service.go
package service

import (
	"context"
	"time"

	pb "textgrpc/proto"

	"textgrpc/internal/model"
	"textgrpc/internal/payload"
	"textgrpc/internal/repository"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type TextService struct {
	pb.UnimplementedTextServiceServer
	repo    repository.TextRepository
	payload payload.TextPayload
}

func NewTextService(repo repository.TextRepository, payload payload.TextPayload) *TextService {
	return &TextService{
		repo:    repo,
		payload: payload,
	}
}

func convertModelToProto(m *model.Text) *pb.Text {
	return &pb.Text{
		Id:        m.ID.Hex(),
		TextCode:  m.TextCode,
		UserCode:  m.UserCode,
		Contenu:   m.Contenu,
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
}

func (s *TextService) CreateText(ctx context.Context, req *pb.CreateTextRequest) (*pb.CreateTextResponse, error) {
	var textCode string
	if req.GetTextCode() == "" {
		var err error
		textCode, err = s.payload.GetCode()
		if err != nil {
			return nil, err
		}
	} else {
		textCode = req.GetTextCode()
	}

	newText := &model.Text{
		TextCode:  textCode,
		UserCode:  req.GetUserCode(),
		Contenu:   req.GetContenu(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	id, err := s.repo.Create(ctx, newText)
	if err != nil {
		return nil, err
	}
	return &pb.CreateTextResponse{Id: id.Hex()}, nil
}

func (s *TextService) GetTextByCode(ctx context.Context, req *pb.GetTextByCodeRequest) (*pb.GetTextByCodeResponse, error) {
	t, err := s.repo.GetByCode(ctx, req.GetTextCode())
	if err != nil {
		return nil, err
	}
	return &pb.GetTextByCodeResponse{Text: convertModelToProto(t)}, nil
}

func (s *TextService) UpdateText(ctx context.Context, req *pb.UpdateTextRequest) (*pb.UpdateTextResponse, error) {
	existingText, err := s.repo.GetByCode(ctx, req.GetTextCode())
	if err != nil {
		return nil, err
	}

	existingText.UserCode = req.GetUserCode()
	existingText.Contenu = req.GetContenu()
	existingText.UpdatedAt = time.Now()

	err = s.repo.Update(ctx, existingText)
	if err != nil {
		return nil, err
	}
	return &pb.UpdateTextResponse{Message: "Text updated successfully"}, nil
}

func (s *TextService) DeleteText(ctx context.Context, req *pb.DeleteTextRequest) (*pb.DeleteTextResponse, error) {
	err := s.repo.Delete(ctx, req.GetTextCode())
	if err != nil {
		return nil, err
	}
	return &pb.DeleteTextResponse{Message: "Text deleted successfully"}, nil
}

func (s *TextService) ListAllTexts(ctx context.Context, req *pb.ListAllTextsRequest) (*pb.ListAllTextsResponse, error) {
	texts, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	var protoTexts []*pb.Text
	for _, t := range texts {
		protoTexts = append(protoTexts, convertModelToProto(t))
	}
	return &pb.ListAllTextsResponse{Texts: protoTexts}, nil
}

func (s *TextService) FindLastText(ctx context.Context, req *pb.FindLastTextRequest) (*pb.FindLastTextResponse, error) {
	t, err := s.repo.FindLastText(ctx)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return &pb.FindLastTextResponse{Text: nil}, nil
	}
	return &pb.FindLastTextResponse{Text: convertModelToProto(t)}, nil
}
