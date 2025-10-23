package service

import (
	"context"
	"encoding/base64"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"videogrpc/internal/common"
	"videogrpc/internal/model"
	"videogrpc/internal/repository"
	pb "videogrpc/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const uploadDir = "uploads"

type VideoService struct {
	pb.UnimplementedFileUploadServiceServer
	repo repository.VideoRepository
}

func NewVideoService(repo repository.VideoRepository) *VideoService {
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err := os.Mkdir(uploadDir, os.ModePerm); err != nil {
			log.Fatalf("Erreur lors de la création du dossier %s: %v", uploadDir, err)
		}
	}
	return &VideoService{
		repo: repo,
	}
}

type File struct {
	Size       uint64
	Data       []byte
	Name       string
	Type       string
	LastAccess time.Time
	Locked     bool
	Mutex      sync.Mutex
}

var fileBuffer = struct {
	sync.RWMutex
	m map[string]*File
}{m: make(map[string]*File)}

func initFile(ch *pb.FileUploadChunkRequest) {
	fileBuffer.Lock()
	defer fileBuffer.Unlock()
	size := int(ch.Size)
	log.Printf("Initialisation du buffer pour %s : taille attendue %d", ch.Uuid, size)
	fileBuffer.m[ch.Uuid] = &File{
		Name:       ch.Name,
		Type:       ch.Type,
		Size:       ch.Size,
		Data:       make([]byte, size),
		LastAccess: time.Now(),
	}
}

func addData(chunk []byte, offset uint64, f *File) {
	f.Mutex.Lock()
	defer f.Mutex.Unlock()
	ofs := int(offset)
	if ofs+len(chunk) <= len(f.Data) {
		copy(f.Data[ofs:], chunk)
	} else {
		log.Printf("Erreur de copie : offset %d + taille chunk %d > taille du buffer %d", ofs, len(chunk), len(f.Data))
	}
}

func determineMimeType(filePath string) string {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".mp4":
		return "video/mp4"
	case ".avi":
		return "video/x-msvideo"
	default:
		return "video/mp4"
	}
}

func (s *VideoService) UploadFileChunk(ctx context.Context, req *pb.FileUploadChunkRequest) (*pb.FileUploadChunkResponse, error) {
	if req.Uuid == "" {
		req.Uuid = uuid.New().String()
	}

	if req.Finished {
		fileBuffer.RLock()
		f, exists := fileBuffer.m[req.Uuid]
		fileBuffer.RUnlock()
		if !exists {
			initFile(req)
			fileBuffer.RLock()
			f = fileBuffer.m[req.Uuid]
			fileBuffer.RUnlock()
		}

		addData(req.Chunk, req.Offset, f)
		log.Printf("Dernier chunk reçu pour le fichier %s", req.Uuid)

		f.Mutex.Lock()
		f.Locked = true
		f.Mutex.Unlock()

		extension := filepath.Ext(f.Name)
		newFileName := uuid.New().String() + extension
		filePath := filepath.Join(uploadDir, newFileName)

		if err := ioutil.WriteFile(filePath, f.Data, 0644); err != nil {
			log.Printf("Erreur lors de l'écriture du fichier %s: %v", filePath, err)
			return nil, status.Errorf(codes.Internal, "écriture du fichier échouée: %v", err)
		}
		log.Printf("Vidéo sauvegardée avec succès dans %s", filePath)

		encoded := base64.StdEncoding.EncodeToString(f.Data)
		dataURL := "data:" + f.Type + ";base64," + encoded

		// Nettoyer le buffer
		fileBuffer.Lock()
		delete(fileBuffer.m, req.Uuid)
		fileBuffer.Unlock()

		return &pb.FileUploadChunkResponse{
			Data: &pb.FileUploadChunkResponse_Info{
				Info: &pb.UploadFileResponse{
					Id:   req.Uuid,
					Size: req.Size,
					Url:  dataURL,
				},
			},
		}, nil
	}

	fileBuffer.RLock()
	f, exists := fileBuffer.m[req.Uuid]
	fileBuffer.RUnlock()
	if !exists {
		initFile(req)
		fileBuffer.RLock()
		f = fileBuffer.m[req.Uuid]
		fileBuffer.RUnlock()
	}
	addData(req.Chunk, req.Offset, f)
	f.Mutex.Lock()
	f.LastAccess = time.Now()
	f.Mutex.Unlock()

	return &pb.FileUploadChunkResponse{
		Data: &pb.FileUploadChunkResponse_Empty{Empty: &pb.Empty{}},
	}, nil
}

func (s *VideoService) SaveVideoMetadata(ctx context.Context, meta *pb.VideoMetadata) (*pb.SaveVideoResponse, error) {
	var code string
	if meta.Code == "" {
		// Génération d’un code vidéo basé sur la dernière vidéo enregistrée
		last, err := s.repo.FindLastVideo(ctx)
		if err != nil || last == nil {
			code = "VI1000001"
		} else {
			code = common.GenerateVideoCode(last.Code)
		}
	} else {
		code = meta.Code
	}

	createdAt := time.Now()
	if meta.CreatedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, meta.CreatedAt); err == nil {
			createdAt = parsed
		}
	}

	finalPath := filepath.Join(uploadDir, filepath.Base(meta.PathVideo))

	video := &model.Video{
		Code:         code,
		UserCode:     meta.UserCode,
		PathVideo:    finalPath,
		Descriptions: meta.Descriptions,
		SizeVideo:    meta.Size,
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}

	_, err := s.repo.Create(ctx, video)
	if err != nil {
		return &pb.SaveVideoResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.SaveVideoResponse{
		Success: true,
		Message: "Video metadata saved",
		Metadata: &pb.VideoMetadata{
			Code:         video.Code,
			UserCode:     video.UserCode,
			PathVideo:    video.PathVideo,
			Descriptions: video.Descriptions,
			Size:         video.SizeVideo,
			CreatedAt:    video.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *VideoService) ListVideo(ctx context.Context, _ *pb.Empty) (*pb.ListVideoResponse, error) {
	videos, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors du listage des vidéos: %v", err)
	}

	var res []*pb.UploadFileResponse
	for _, vid := range videos {
		data, err := ioutil.ReadFile(vid.PathVideo)
		if err != nil {
			continue
		}
		mime := determineMimeType(vid.PathVideo)
		url := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		res = append(res, &pb.UploadFileResponse{
			Id:   vid.ID.Hex(),
			Size: uint64(vid.SizeVideo),
			Url:  url,
		})
	}
	return &pb.ListVideoResponse{Videos: res}, nil
}

func (s *VideoService) GetVideoByCode(ctx context.Context, req *pb.GetVideoByCodeRequest) (*pb.GetVideoByCodeResponse, error) {
	vid, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "vidéo introuvable pour le code %s: %v", req.Code, err)
	}

	data, err := ioutil.ReadFile(vid.PathVideo)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la lecture du fichier vidéo: %v", err)
	}
	mime := determineMimeType(vid.PathVideo)
	urlVideo := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)

	metadata := &pb.VideoMetadata{
		Code:         vid.Code,
		UserCode:     vid.UserCode,
		PathVideo:    vid.PathVideo,
		Descriptions: vid.Descriptions,
		Size:         vid.SizeVideo,
		CreatedAt:    vid.CreatedAt.Format(time.RFC3339),
	}

	return &pb.GetVideoByCodeResponse{
		Metadata: metadata,
		UrlVideo: urlVideo,
	}, nil
}

func (s *VideoService) UpdateVideoMetadata(ctx context.Context, req *pb.UpdateVideoRequest) (*pb.UpdateVideoResponse, error) {
	vid, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "vidéo introuvable pour le code %s: %v", req.Code, err)
	}

	if req.UserCode != "" {
		vid.UserCode = req.UserCode
	}
	if req.PathVideo != "" {
		vid.PathVideo = filepath.Join(uploadDir, req.PathVideo)
	}
	if req.Descriptions != "" {
		vid.Descriptions = req.Descriptions
	}
	if req.Size != 0 {
		vid.SizeVideo = req.Size
	}
	if req.UpdatedAt != "" {
		if updatedAt, err := time.Parse(time.RFC3339, req.UpdatedAt); err == nil {
			vid.UpdatedAt = updatedAt
		} else {
			vid.UpdatedAt = time.Now()
		}
	} else {
		vid.UpdatedAt = time.Now()
	}

	if err := s.repo.Update(ctx, vid); err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la mise à jour: %v", err)
	}

	return &pb.UpdateVideoResponse{
		Success: true,
		Message: "Video metadata updated",
		Metadata: &pb.VideoMetadata{
			Code:         vid.Code,
			UserCode:     vid.UserCode,
			PathVideo:    vid.PathVideo,
			Descriptions: vid.Descriptions,
			Size:         vid.SizeVideo,
			CreatedAt:    vid.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *VideoService) DeleteVideo(ctx context.Context, req *pb.DeleteVideoRequest) (*pb.DeleteVideoResponse, error) {
	vid, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "vidéo introuvable pour le code %s: %v", req.Code, err)
	}

	if err := s.repo.Delete(ctx, vid.Code); err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la suppression en base: %v", err)
	}

	if _, err := os.Stat(vid.PathVideo); err == nil {
		if err = os.Remove(vid.PathVideo); err != nil {
			log.Printf("Erreur lors de la suppression du fichier vidéo: %v", err)
		}
	}

	return &pb.DeleteVideoResponse{
		Success: true,
		Message: "Vidéo supprimée avec succès",
	}, nil
}

func WatchBuffer(cleanupInterval, fileTimeout, maxFiles int) {
	ticker := time.NewTicker(time.Duration(cleanupInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		cleanupFiles(fileTimeout, maxFiles)
	}
}

func cleanupFiles(fileTimeout, maxFiles int) {
	fileBuffer.Lock()
	defer fileBuffer.Unlock()

	now := time.Now()
	count := 0

	for key, f := range fileBuffer.m {
		f.Mutex.Lock()
		if !f.Locked && now.Sub(f.LastAccess) > time.Duration(fileTimeout)*time.Second {
			delete(fileBuffer.m, key)
			count++
		}
		f.Mutex.Unlock()
		if count >= maxFiles {
			break
		}
	}

	if count > 0 {
		log.Printf("WatchBuffer: %d fichiers nettoyés", count)
	}
}
