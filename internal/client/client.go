package client

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	pb "github.com/david/grpc-filetransfer/gen/transfer"
	"github.com/david/grpc-filetransfer/internal/config"
)

func Upload(client pb.FileTransferClient, filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}
	totalSize := info.Size()
	fileName := filepath.Base(filePath)

	stream, err := client.Upload(context.Background())
	if err != nil {
		return fmt.Errorf("create upload stream: %w", err)
	}

	// Send metadata first.
	if err := stream.Send(&pb.UploadRequest{
		Payload: &pb.UploadRequest_Metadata{
			Metadata: &pb.FileInfo{
				Name: fileName,
				Size: totalSize,
			},
		},
	}); err != nil {
		return fmt.Errorf("send metadata: %w", err)
	}

	// Stream chunks.
	buf := make([]byte, config.ChunkSize)
	var sent int64
	for {
		n, err := f.Read(buf)
		if n > 0 {
			if sendErr := stream.Send(&pb.UploadRequest{
				Payload: &pb.UploadRequest_Chunk{
					Chunk: buf[:n],
				},
			}); sendErr != nil {
				return fmt.Errorf("send chunk: %w", sendErr)
			}
			sent += int64(n)
			printProgress("uploading", sent, totalSize)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return fmt.Errorf("close stream: %w", err)
	}

	fmt.Printf("\nupload complete: %s (%d bytes, sha256: %s)\n",
		resp.Info.Name, resp.Info.Size, resp.Info.Sha256)
	return nil
}

func Download(client pb.FileTransferClient, name, destPath string) error {
	stream, err := client.Download(context.Background(), &pb.DownloadRequest{Name: name})
	if err != nil {
		return fmt.Errorf("create download stream: %w", err)
	}

	// First message should be metadata.
	resp, err := stream.Recv()
	if err != nil {
		return fmt.Errorf("receive metadata: %w", err)
	}
	meta := resp.GetMetadata()
	if meta == nil {
		return fmt.Errorf("expected metadata as first message")
	}
	totalSize := meta.Size

	// If destPath is a directory, append the filename.
	if info, err := os.Stat(destPath); err == nil && info.IsDir() {
		destPath = filepath.Join(destPath, name)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	var received int64
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("receive chunk: %w", err)
		}
		chunk := resp.GetChunk()
		if chunk == nil {
			continue
		}
		n, err := f.Write(chunk)
		if err != nil {
			return fmt.Errorf("write chunk: %w", err)
		}
		received += int64(n)
		printProgress("downloading", received, totalSize)
	}

	fmt.Printf("\ndownload complete: %s -> %s (%d bytes, sha256: %s)\n",
		name, destPath, meta.Size, meta.Sha256)
	return nil
}

func ListFiles(client pb.FileTransferClient) error {
	resp, err := client.ListFiles(context.Background(), &pb.ListFilesRequest{})
	if err != nil {
		return fmt.Errorf("list files: %w", err)
	}

	if len(resp.Files) == 0 {
		fmt.Println("no files found")
		return nil
	}

	fmt.Printf("%-30s %12s  %-16s  %s\n", "NAME", "SIZE", "SHA256", "MODIFIED")
	fmt.Println("----------------------------  ------------  ----------------  -------------------")
	for _, f := range resp.Files {
		hash := f.Sha256
		if len(hash) > 16 {
			hash = hash[:16]
		}
		fmt.Printf("%-30s %12d  %-16s  %d\n", f.Name, f.Size, hash, f.ModifiedUnix)
	}
	return nil
}

func printProgress(label string, current, total int64) {
	if total <= 0 {
		fmt.Fprintf(os.Stderr, "\r%s: %d bytes", label, current)
		return
	}
	pct := float64(current) / float64(total) * 100
	fmt.Fprintf(os.Stderr, "\r%s: %.1f%% (%d / %d bytes)", label, pct, current, total)
}
