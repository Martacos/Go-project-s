package service

import (
	"context"
	"encoding/base64"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"videos/internal/common"
	"videos/internal/model"
	"videos/internal/repository"
	pb "videos/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const uploadDir = "uploads"

type FileUploadServiceImpl struct {
	pb.UnimplementedFileUploadServiceServer
	repo repository.VideoRepository
}

func NewFileUploadServiceImpl(repo repository.VideoRepository) *FileUploadServiceImpl {
	return &FileUploadServiceImpl{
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

func init() {
	cwd, err := os.Getwd()
	if err == nil {
		log.Printf("Répertoire de travail courant: %s", cwd)
	}

	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		log.Printf("Création du dossier %s", uploadDir)
		if err := os.Mkdir(uploadDir, os.ModePerm); err != nil {
			log.Fatalf("Erreur création du dossier %s: %v", uploadDir, err)
		}
	}
}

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
		log.Printf("Erreur de copie : offset %d + len(chunk) %d > taille du buffer %d", ofs, len(chunk), len(f.Data))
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

func processVideo(sourcePath string, destDir string) error {
	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		if err := os.Mkdir(destDir, os.ModePerm); err != nil {
			log.Printf("Erreur création du dossier %s: %v", destDir, err)
			return err
		}
	}

	preset := "medium"
	crf360 := "28"
	crf480 := "23"

	outPath360 := filepath.Join(destDir, "360p_"+filepath.Base(sourcePath))
	cmd360 := exec.Command("ffmpeg", "-i", sourcePath,
		"-vf", "scale=-2:360",
		"-c:v", "libx264",
		"-preset", preset,
		"-crf", crf360,
		outPath360)
	if err := cmd360.Run(); err != nil {
		log.Printf("Erreur lors de l'encodage en 360p: %v", err)
		return err
	}

	outPath480 := filepath.Join(destDir, "480p_"+filepath.Base(sourcePath))
	cmd480 := exec.Command("ffmpeg", "-i", sourcePath,
		"-vf", "scale=-2:480",
		"-c:v", "libx264",
		"-preset", preset,
		"-crf", crf480,
		outPath480)
	if err := cmd480.Run(); err != nil {
		log.Printf("Erreur lors de l'encodage en 480p: %v", err)
		return err
	}

	thumbPath := filepath.Join(destDir, "thumb_"+filepath.Base(sourcePath)+".jpg")
	cmdThumb := exec.Command("ffmpeg", "-i", sourcePath, "-ss", "00:00:10", "-vframes", "1", thumbPath)
	if err := cmdThumb.Run(); err != nil {
		log.Printf("Erreur lors de la génération de la miniature: %v", err)
		return err
	}

	return nil
}

func (s *FileUploadServiceImpl) UploadFileChunk(ctx context.Context, c *pb.FileUploadChunkRequest) (*pb.FileUploadChunkResponse, error) {
	if c.Finished {
		fileBuffer.RLock()
		f, exists := fileBuffer.m[c.Uuid]
		fileBuffer.RUnlock()
		if !exists {
			initFile(c)
			fileBuffer.RLock()
			f = fileBuffer.m[c.Uuid]
			fileBuffer.RUnlock()
		}
		addData(c.Chunk, c.Offset, f)

		log.Printf("Dernier chunk reçu pour le fichier %s", c.Uuid)

		f.Mutex.Lock()
		f.Locked = true
		f.Mutex.Unlock()

		filePath := filepath.Join(uploadDir, f.Name)
		log.Printf("Ecriture du fichier %s de taille %d octets", filePath, len(f.Data))

		if err := ioutil.WriteFile(filePath, f.Data, 0644); err != nil {
			log.Printf("Erreur lors de l'écriture du fichier %s: %v", filePath, err)
			return nil, status.Errorf(codes.Internal, "écriture fichier échouée: %v", err)
		} else {
			log.Printf("Fichier sauvegardé avec succès dans %s", filePath)
		}

		go func(source string) {
			destDir := "processed_videos"
			if err := processVideo(source, destDir); err != nil {
				log.Printf("Erreur traitement vidéo: %v", err)
			} else {
				log.Printf("Vidéo traitée avec succès: %s", source)
			}
		}(filePath)

		encoded := base64.StdEncoding.EncodeToString(f.Data)
		dataURL := "data:" + f.Type + ";base64," + encoded

		fileBuffer.Lock()
		delete(fileBuffer.m, c.Uuid)
		fileBuffer.Unlock()

		return &pb.FileUploadChunkResponse{
			Data: &pb.FileUploadChunkResponse_Info{
				Info: &pb.UploadFileResponse{
					Id:   c.Uuid,
					Size: c.Size,
					Url:  dataURL,
				},
			},
		}, nil
	}

	fileBuffer.RLock()
	f, exists := fileBuffer.m[c.Uuid]
	fileBuffer.RUnlock()
	if !exists {
		initFile(c)
		fileBuffer.RLock()
		f = fileBuffer.m[c.Uuid]
		fileBuffer.RUnlock()
	}
	addData(c.Chunk, c.Offset, f)
	f.Mutex.Lock()
	f.LastAccess = time.Now()
	f.Mutex.Unlock()

	return &pb.FileUploadChunkResponse{
		Data: &pb.FileUploadChunkResponse_Empty{Empty: &pb.Empty{}},
	}, nil
}

func (s *FileUploadServiceImpl) SaveVideoMetadata(ctx context.Context, meta *pb.VideoMetadata) (*pb.SaveVideoResponse, error) {
	var code string
	if meta.Code == "" {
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

	video := &model.Video{
		Code:         code,
		UserCode:     meta.UserCode,
		PathVideo:    meta.PathVideo,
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

func (s *FileUploadServiceImpl) ListVideo(ctx context.Context, _ *pb.Empty) (*pb.ListVideoResponse, error) {
	videos, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "erreur listage vidéos: %v", err)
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

func (s *FileUploadServiceImpl) GetVideoByCode(ctx context.Context, req *pb.GetVideoByCodeRequest) (*pb.GetVideoByCodeResponse, error) {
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

func (s *FileUploadServiceImpl) UpdateVideoMetadata(ctx context.Context, req *pb.UpdateVideoRequest) (*pb.UpdateVideoResponse, error) {
	vid, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "vidéo introuvable pour le code %s: %v", req.Code, err)
	}

	if req.UserCode != "" {
		vid.UserCode = req.UserCode
	}
	if req.PathVideo != "" {
		vid.PathVideo = req.PathVideo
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

func (s *FileUploadServiceImpl) DeleteVideo(ctx context.Context, req *pb.DeleteVideoRequest) (*pb.DeleteVideoResponse, error) {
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
