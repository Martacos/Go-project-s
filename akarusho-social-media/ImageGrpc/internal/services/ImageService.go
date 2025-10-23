package services

import (
	"context"
	"encoding/base64"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"imagegrpc/internal/common"
	"imagegrpc/internal/model"
	"imagegrpc/internal/repository"
	pb "imagegrpc/proto"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const uploadDir = "uploads"

type ImageService struct {
	pb.UnimplementedFileUploadServiceServer
	repo repository.ImageRepository
}

func NewImageService(repo repository.ImageRepository) *ImageService {
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err := os.Mkdir(uploadDir, os.ModePerm); err != nil {
			log.Fatalf("Erreur création dossier %s: %v", uploadDir, err)
		}
	}
	return &ImageService{repo: repo}
}

// ---------------------------------------------------------------------
// Structures et fonctions pour la gestion des uploads par chunks
// ---------------------------------------------------------------------

// File représente un fichier en cours d'upload.
type File struct {
	Size       uint64    // Taille totale attendue
	Data       []byte    // Buffer pour contenir l'intégralité des données reçues
	Name       string    // Nom d'origine, remplacé par le nouveau nom généré (UUID + extension)
	Type       string    // MIME type
	LastAccess time.Time // Date de dernière activité sur ce fichier
	Locked     bool      // Indique si l'upload est terminé
	Mutex      sync.Mutex
}

// fileBuffer est un buffer global protégé par un RWMutex qui stocke les fichiers en cours d'upload.
var fileBuffer = struct {
	sync.RWMutex
	m map[string]*File
}{m: make(map[string]*File)}

// initFile crée une nouvelle entrée dans le buffer pour l'upload d'un fichier.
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

// addData copie les données reçues (chunk) dans le buffer à l'offset indiqué.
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

// ---------------------------------------------------------------------
// Implémentation des méthodes du service gRPC
// ---------------------------------------------------------------------

// UploadFileChunk reçoit un chunk de données et gère la construction du fichier.
// Le champ Finished indique le dernier chunk.
func (s *ImageService) UploadFileChunk(ctx context.Context, req *pb.FileUploadChunkRequest) (*pb.FileUploadChunkResponse, error) {
	// Si le champ UUID est vide, on génère un identifiant unique.
	if req.Uuid == "" {
		req.Uuid = uuid.New().String()
	}

	// Pour un chunk final, on vérifie l'existence dans le buffer.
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

		// Vérifier que l'upload n'est pas déjà finalisé.
		f.Mutex.Lock()
		if f.Locked {
			f.Mutex.Unlock()
			return nil, status.Errorf(codes.FailedPrecondition, "upload déjà finalisé pour l'UUID %s", req.Uuid)
		}
		f.Mutex.Unlock()

		// Ajout du chunk au buffer.
		addData(req.Chunk, req.Offset, f)

		// On verrouille le fichier pour indiquer que l'upload est terminé.
		f.Mutex.Lock()
		f.Locked = true
		f.Mutex.Unlock()

		// Génération du nom du fichier en conservant l'extension d'origine.
		extension := filepath.Ext(f.Name)
		randomFileName := uuid.New().String() + extension
		filePath := filepath.Join(uploadDir, randomFileName)

		// Écriture des données sur le disque.
		if err := ioutil.WriteFile(filePath, f.Data, 0644); err != nil {
			return nil, status.Errorf(codes.Internal, "écriture fichier échouée: %v", err)
		}

		// Création d'une URL data:image encodée en base64 (optionnel).
		encoded := base64.StdEncoding.EncodeToString(f.Data)
		dataURL := "data:" + f.Type + ";base64," + encoded

		// Mise à jour du nom dans le buffer.
		f.Mutex.Lock()
		f.Name = randomFileName
		f.Mutex.Unlock()

		// Nettoyage du buffer.
		fileBuffer.Lock()
		delete(fileBuffer.m, req.Uuid)
		fileBuffer.Unlock()

		return &pb.FileUploadChunkResponse{
			Data: &pb.FileUploadChunkResponse_Info{
				Info: &pb.UploadFileResponse{
					Id:       req.Uuid,
					Size:     req.Size,
					Url:      dataURL,
					FileName: randomFileName,
				},
			},
		}, nil
	}

	// Pour les chunks non finaux.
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
	// Mise à jour du LastAccess.
	f.Mutex.Lock()
	f.LastAccess = time.Now()
	f.Mutex.Unlock()

	return &pb.FileUploadChunkResponse{
		Data: &pb.FileUploadChunkResponse_Empty{Empty: &pb.Empty{}},
	}, nil
}

// SaveImageMetadata reçoit les métadonnées depuis le client, complète le code image et enregistre
// les métadonnées en base via le repository.
func (s *ImageService) SaveImageMetadata(ctx context.Context, meta *pb.ImageMetadata) (*pb.SaveImageResponse, error) {
	var code string
	if meta.Code == "" {
		// Génération d'un nouveau code image à partir de la dernière image enregistrée.
		last, err := s.repo.FindLastImage(ctx)
		if err != nil || last == nil {
			code = "IM10000001"
		} else {
			code = common.GenerateImageCode(last.Code)
		}
	} else {
		code = meta.Code
	}

	// Conversion ou définition de la date de création.
	createdAt := time.Now()
	if meta.CreatedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, meta.CreatedAt); err == nil {
			createdAt = parsed
		}
	}

	// Extraction du nom final du fichier et construction du chemin complet.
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

	// Insertion en base de données.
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

// ListImages récupère toutes les images depuis la base et retourne leur URL en base64.
func (s *ImageService) ListImages(ctx context.Context, _ *pb.Empty) (*pb.ListImagesResponse, error) {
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

// GetImageByCode récupère l'image et ses métadonnées d'après le code donné.
func (s *ImageService) GetImageByCode(ctx context.Context, req *pb.GetImageByCodeRequest) (*pb.GetImageByCodeResponse, error) {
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
func (s *ImageService) UpdateImageMetadata(ctx context.Context, req *pb.UpdateImageRequest) (*pb.UpdateImageResponse, error) {
	img, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "image introuvable pour le code %s: %v", req.Code, err)
	}

	if req.UserCode != "" {
		img.UserCode = req.UserCode
	}
	if req.PathImage != "" {
		// Reconstitution du chemin complet à partir du nom final fourni.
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

// DeleteImage supprime l'image sur disque ainsi que ses métadonnées en base.
func (s *ImageService) DeleteImage(ctx context.Context, req *pb.DeleteImageRequest) (*pb.DeleteImageResponse, error) {
	img, err := s.repo.GetByCode(ctx, req.Code)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "image introuvable pour le code %s: %v", req.Code, err)
	}

	if err := s.repo.Delete(ctx, img.Code); err != nil {
		return nil, status.Errorf(codes.Internal, "erreur lors de la suppression en base: %v", err)
	}

	// Suppression du fichier sur disque (si présent).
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

// ---------------------------------------------------------------------
// (Optionnel) Fonction de nettoyage du buffer pour supprimer les uploads inactifs.
// ---------------------------------------------------------------------

// WatchBuffer surveille et nettoie le buffer des uploads inactifs.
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
