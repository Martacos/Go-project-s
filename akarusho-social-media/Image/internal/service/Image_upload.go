package service

import (
	"context"
	"encoding/base64"
	"image/internal/common"
	"image/internal/model"
	"image/internal/repository"
	pb "image/proto"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid" // Pour générer un identifiant unique
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const uploadDir = "uploads"

// FileUploadServiceImpl implémente les méthodes définies dans le proto.
type FileUploadServiceImpl struct {
	pb.UnimplementedFileUploadServiceServer
	repo repository.ImageRepository
}

// Constructeur.
func NewFileUploadServiceImpl(repo repository.ImageRepository) *FileUploadServiceImpl {
	return &FileUploadServiceImpl{repo: repo}
}

// Structure représentant un fichier en cours d'upload.
type File struct {
	Size       uint64
	Data       []byte
	Name       string // Contient initialement le nom d'origine, puis remplacé par le nom généré.
	Type       string
	LastAccess time.Time
	Locked     bool
	Mutex      sync.Mutex
}

// Buffer global pour stocker temporairement les fichiers en cours d'upload.
var fileBuffer = struct {
	sync.RWMutex
	m map[string]*File
}{m: make(map[string]*File)}

// Création du dossier d'upload s'il n'existe pas.
func init() {
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err := os.Mkdir(uploadDir, os.ModePerm); err != nil {
			log.Fatalf("Erreur création dossier %s: %v", uploadDir, err)
		}
	}
}

// initFile initialise un fichier dans le buffer à partir de la requête de chunk.
func initFile(ch *pb.FileUploadChunkRequest) {
	fileBuffer.Lock()
	defer fileBuffer.Unlock()
	fileBuffer.m[ch.Uuid] = &File{
		Name:       ch.Name,
		Type:       ch.Type,
		Size:       ch.Size,
		Data:       make([]byte, ch.Size),
		LastAccess: time.Now(),
	}
}

// addData ajoute les données reçues au fichier déjà présent dans le buffer.
func addData(chunk []byte, offset uint64, f *File) {
	f.Mutex.Lock()
	defer f.Mutex.Unlock()
	if offset+uint64(len(chunk)) <= f.Size {
		copy(f.Data[offset:], chunk)
	}
}

// determineMimeType détermine le type MIME basé sur l'extension du fichier.
func determineMimeType(filePath string) string {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".png", ".PNG":
		return "image/png"
	case ".gif", ".GIF":
		return "image/gif"
	default:
		return "image/jpeg"
	}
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
		// Vérifier si le fichier a déjà été finalisé
		f.Mutex.Lock()
		if f.Locked {
			f.Mutex.Unlock()
			return nil, status.Errorf(codes.FailedPrecondition, "upload déjà finalisé pour l'UUID %s", c.Uuid)
		}
		f.Mutex.Unlock()

		// Ajout des données
		addData(c.Chunk, c.Offset, f)

		// Marquer le fichier comme verrouillé
		f.Mutex.Lock()
		f.Locked = true
		f.Mutex.Unlock()

		// Générer le nom aléatoire en conservant l’extension du nom original
		extension := filepath.Ext(f.Name)
		randomFileName := uuid.New().String() + extension
		filePath := filepath.Join(uploadDir, randomFileName)

		// Écrire le fichier sur le disque
		if err := ioutil.WriteFile(filePath, f.Data, 0644); err != nil {
			return nil, status.Errorf(codes.Internal, "écriture fichier échouée: %v", err)
		}

		// Créer l'URL data:image
		encoded := base64.StdEncoding.EncodeToString(f.Data)
		dataURL := "data:" + f.Type + ";base64," + encoded

		// Mettre à jour le nom dans l'objet
		f.Mutex.Lock()
		f.Name = randomFileName
		f.Mutex.Unlock()

		// Retirer de la mémoire
		fileBuffer.Lock()
		delete(fileBuffer.m, c.Uuid)
		fileBuffer.Unlock()

		return &pb.FileUploadChunkResponse{
			Data: &pb.FileUploadChunkResponse_Info{
				Info: &pb.UploadFileResponse{
					Id:       c.Uuid,
					Size:     c.Size,
					Url:      dataURL,
					FileName: randomFileName,
				},
			},
		}, nil
	}

	// Pour les chunks non finaux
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

func (s *FileUploadServiceImpl) SaveImageMetadata(ctx context.Context, meta *pb.ImageMetadata) (*pb.SaveImageResponse, error) {
	var code string
	if meta.Code == "" {
		last, err := s.repo.FindLastImage(ctx)
		if err != nil || last == nil {
			code = "IM1000001"
		} else {
			code = common.GenerateImageCode(last.Code)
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

	// Extraction du nom final et reconstruction du chemin complet
	fileName := filepath.Base(meta.PathImage)
	fullPath := filepath.Join(uploadDir, fileName)

	image := &model.Image{
		ID:           primitive.NewObjectID(),
		Code:         code,
		UserCode:     meta.UserCode,
		PathImage:    fullPath,
		Descriptions: meta.Descriptions,
		SizeImage:    int64(meta.Size),
		CreatedAt:    createdAt,
		UpdatedAt:    createdAt,
	}

	_, err := s.repo.Create(ctx, image)
	if err != nil {
		return &pb.SaveImageResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.SaveImageResponse{
		Success: true,
		Message: "Image metadata saved",
		Metadata: &pb.ImageMetadata{
			Code:         image.Code,
			UserCode:     image.UserCode,
			PathImage:    image.PathImage,
			Descriptions: image.Descriptions,
			Size:         image.SizeImage,
			CreatedAt:    image.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// ListImages liste toutes les images et retourne leur URL en base64.
func (s *FileUploadServiceImpl) ListImages(ctx context.Context, _ *pb.Empty) (*pb.ListImagesResponse, error) {
	images, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "erreur listage images: %v", err)
	}

	var res []*pb.UploadFileResponse
	for _, img := range images {
		data, err := ioutil.ReadFile(img.PathImage)
		if err != nil {
			continue
		}
		mime := determineMimeType(img.PathImage)
		url := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)

		res = append(res, &pb.UploadFileResponse{
			Id:   img.ID.Hex(),
			Size: uint64(img.SizeImage),
			Url:  url,
		})
	}
	return &pb.ListImagesResponse{Images: res}, nil
}

// GetImageByCode récupère une image via son code.
func (s *FileUploadServiceImpl) GetImageByCode(ctx context.Context, req *pb.GetImageByCodeRequest) (*pb.GetImageByCodeResponse, error) {
	image, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "image introuvable pour le code %s: %v", req.Code, err)
	}

	data, err := ioutil.ReadFile(image.PathImage)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la lecture du fichier image: %v", err)
	}

	mime := determineMimeType(image.PathImage)
	urlImage := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)

	metadata := &pb.ImageMetadata{
		Code:         image.Code,
		UserCode:     image.UserCode,
		PathImage:    image.PathImage,
		Descriptions: image.Descriptions,
		Size:         image.SizeImage,
		CreatedAt:    image.CreatedAt.Format(time.RFC3339),
	}

	return &pb.GetImageByCodeResponse{
		Metadata: metadata,
		UrlImage: urlImage,
	}, nil
}

// UpdateImageMetadata met à jour les métadonnées de l'image.
func (s *FileUploadServiceImpl) UpdateImageMetadata(ctx context.Context, req *pb.UpdateImageRequest) (*pb.UpdateImageResponse, error) {
	img, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "image introuvable pour le code %s: %v", req.Code, err)
	}

	if req.UserCode != "" {
		img.UserCode = req.UserCode
	}
	if req.PathImage != "" {
		// Reconstitution du chemin complet à partir du nom final fourni
		img.PathImage = filepath.Join(uploadDir, req.PathImage)
	}
	if req.Descriptions != "" {
		img.Descriptions = req.Descriptions
	}
	if req.Size != 0 {
		img.SizeImage = int64(req.Size)
	}
	if req.UpdatedAt != "" {
		if updatedAt, err := time.Parse(time.RFC3339, req.UpdatedAt); err == nil {
			img.UpdatedAt = updatedAt
		} else {
			img.UpdatedAt = time.Now()
		}
	} else {
		img.UpdatedAt = time.Now()
	}

	if err := s.repo.Update(ctx, img); err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la mise à jour: %v", err)
	}

	return &pb.UpdateImageResponse{
		Success: true,
		Message: "Image metadata updated",
		Metadata: &pb.ImageMetadata{
			Code:         img.Code,
			UserCode:     img.UserCode,
			PathImage:    img.PathImage,
			Descriptions: img.Descriptions,
			Size:         img.SizeImage,
			CreatedAt:    img.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

// DeleteImage supprime l'image (métadonnées et fichier sur disque).
func (s *FileUploadServiceImpl) DeleteImage(ctx context.Context, req *pb.DeleteImageRequest) (*pb.DeleteImageResponse, error) {
	img, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "image introuvable pour le code %s: %v", req.Code, err)
	}

	if err := s.repo.Delete(ctx, img.Code); err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la suppression dans la base: %v", err)
	}

	if _, err := os.Stat(img.PathImage); err == nil {
		if err = os.Remove(img.PathImage); err != nil {
			log.Printf("Erreur lors de la suppression du fichier image: %v", err)
		}
	}

	return &pb.DeleteImageResponse{
		Success: true,
		Message: "Image supprimée avec succès",
	}, nil
}

// WatchBuffer nettoie le buffer des uploads inactifs.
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
	for key, file := range fileBuffer.m {
		file.Mutex.Lock()
		if !file.Locked && now.Sub(file.LastAccess) > time.Duration(fileTimeout)*time.Second {
			delete(fileBuffer.m, key)
			count++
		}
		file.Mutex.Unlock()
		if count >= maxFiles {
			break
		}
	}
	if count > 0 {
		log.Printf("WatchBuffer: %d fichiers nettoyés", count)
	}
}
