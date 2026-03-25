package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "github.com/david/grpc-filetransfer/gen/transfer"
	"github.com/david/grpc-filetransfer/internal/config"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedFileTransferServer
	uploadDir string
}

func New(uploadDir string) *Server {
	return &Server{uploadDir: uploadDir}
}

func (s *Server) Upload(stream pb.FileTransfer_UploadServer) error {
	// First message must be metadata.
	req, err := stream.Recv()
	if err != nil {
		return status.Error(codes.Internal, "failed to receive metadata")
	}
	meta := req.GetMetadata()
	if meta == nil || meta.Name == "" {
		return status.Error(codes.InvalidArgument, "first message must contain file metadata with name")
	}
	if err := validateFilename(meta.Name); err != nil {
		return err
	}

	destPath := filepath.Join(s.uploadDir, meta.Name)
	f, err := os.Create(destPath)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to create file: %v", err)
	}
	defer f.Close()

	hasher := sha256.New()
	var totalSize int64

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			os.Remove(destPath)
			return status.Errorf(codes.Internal, "failed to receive chunk: %v", err)
		}
		chunk := req.GetChunk()
		if chunk == nil {
			continue
		}
		n, err := f.Write(chunk)
		if err != nil {
			os.Remove(destPath)
			return status.Errorf(codes.Internal, "failed to write chunk: %v", err)
		}
		hasher.Write(chunk)
		totalSize += int64(n)
	}

	return stream.SendAndClose(&pb.UploadResponse{
		Info: &pb.FileInfo{
			Name:         meta.Name,
			Size:         totalSize,
			Sha256:       hex.EncodeToString(hasher.Sum(nil)),
			ModifiedUnix: time.Now().Unix(),
		},
	})
}

func (s *Server) Download(req *pb.DownloadRequest, stream pb.FileTransfer_DownloadServer) error {
	if req.Name == "" {
		return status.Error(codes.InvalidArgument, "file name is required")
	}
	if err := validateFilename(req.Name); err != nil {
		return err
	}

	filePath := filepath.Join(s.uploadDir, req.Name)
	info, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return status.Errorf(codes.NotFound, "file %q not found", req.Name)
	}
	if err != nil {
		return status.Errorf(codes.Internal, "failed to stat file: %v", err)
	}

	f, err := os.Open(filePath)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to open file: %v", err)
	}
	defer f.Close()

	// Compute hash.
	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return status.Errorf(codes.Internal, "failed to compute hash: %v", err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return status.Errorf(codes.Internal, "failed to seek file: %v", err)
	}

	// Send metadata first.
	if err := stream.Send(&pb.DownloadResponse{
		Payload: &pb.DownloadResponse_Metadata{
			Metadata: &pb.FileInfo{
				Name:         req.Name,
				Size:         info.Size(),
				Sha256:       hex.EncodeToString(hasher.Sum(nil)),
				ModifiedUnix: info.ModTime().Unix(),
			},
		},
	}); err != nil {
		return status.Errorf(codes.Internal, "failed to send metadata: %v", err)
	}

	// Stream chunks.
	buf := make([]byte, config.ChunkSize)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			if sendErr := stream.Send(&pb.DownloadResponse{
				Payload: &pb.DownloadResponse_Chunk{
					Chunk: buf[:n],
				},
			}); sendErr != nil {
				return status.Errorf(codes.Internal, "failed to send chunk: %v", sendErr)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return status.Errorf(codes.Internal, "failed to read file: %v", err)
		}
	}

	return nil
}

func (s *Server) ListFiles(_ context.Context, _ *pb.ListFilesRequest) (*pb.ListFilesResponse, error) {
	entries, err := os.ReadDir(s.uploadDir)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to read directory: %v", err)
	}

	var files []*pb.FileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}

		filePath := filepath.Join(s.uploadDir, entry.Name())
		hash, err := computeHash(filePath)
		if err != nil {
			continue
		}

		files = append(files, &pb.FileInfo{
			Name:         entry.Name(),
			Size:         info.Size(),
			Sha256:       hash,
			ModifiedUnix: info.ModTime().Unix(),
		})
	}

	return &pb.ListFilesResponse{Files: files}, nil
}

func validateFilename(name string) error {
	if strings.ContainsAny(name, "/\\") {
		return status.Error(codes.InvalidArgument, "filename must not contain path separators")
	}
	if name == "." || name == ".." {
		return status.Error(codes.InvalidArgument, "invalid filename")
	}
	return nil
}

func computeHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hash: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
